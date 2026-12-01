package cron

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// cronSpec 描述一个 cron 表达式或 @every 间隔的匹配规则。
//
// every 大于 0 时表示 @every 固定间隔，此时不会使用各字段的集合；
// 否则按秒、分、时、日、月、周的集合匹配日历时间。
type cronSpec struct {
	every  time.Duration
	second map[int]bool
	minute map[int]bool
	hour   map[int]bool
	dom    map[int]bool
	month  map[int]bool
	dow    map[int]bool

	domWildcard bool // 日字段是否为通配符
	dowWildcard bool // 周字段是否为通配符
}

var monthNames = map[string]int{
	"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4, "MAY": 5, "JUN": 6,
	"JUL": 7, "AUG": 8, "SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12,
}

var weekdayNames = map[string]int{
	"SUN": 0, "MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6,
}

// parseCron 解析 cron 表达式或描述符。
func parseCron(expr string) (*cronSpec, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, fmt.Errorf("cron: 表达式不能为空")
	}
	if strings.HasPrefix(expr, "@") {
		return parseDescriptor(expr)
	}

	fields := strings.Fields(expr)
	switch len(fields) {
	case 5:
		// 5 字段表达式：分 时 日 月 周，秒固定为 0。
		fields = append([]string{"0"}, fields...)
	case 6:
	default:
		return nil, fmt.Errorf("cron: 表达式应包含 5 或 6 个字段，实际为 %d 个", len(fields))
	}

	spec := &cronSpec{}
	var err error

	if spec.second, _, err = parseField(fields[0], 0, 59, nil, false); err != nil {
		return nil, fieldError("秒", fields[0], err)
	}
	if spec.minute, _, err = parseField(fields[1], 0, 59, nil, false); err != nil {
		return nil, fieldError("分", fields[1], err)
	}
	if spec.hour, _, err = parseField(fields[2], 0, 23, nil, false); err != nil {
		return nil, fieldError("时", fields[2], err)
	}
	if spec.dom, spec.domWildcard, err = parseField(fields[3], 1, 31, nil, false); err != nil {
		return nil, fieldError("日", fields[3], err)
	}
	if spec.month, _, err = parseField(fields[4], 1, 12, monthNames, false); err != nil {
		return nil, fieldError("月", fields[4], err)
	}
	if spec.dow, spec.dowWildcard, err = parseField(fields[5], 0, 7, weekdayNames, true); err != nil {
		return nil, fieldError("周", fields[5], err)
	}
	// 周日既可以写成 0，也可以写成 7。
	if spec.dow[7] {
		spec.dow[0] = true
		delete(spec.dow, 7)
	}
	if spec.Next(time.Now()).IsZero() {
		return nil, fmt.Errorf("cron: 表达式在可预见的时间范围内不会触发")
	}

	return spec, nil
}

// parseDescriptor 解析 @every 与常用日历描述符。
func parseDescriptor(expr string) (*cronSpec, error) {
	text := strings.TrimSpace(expr)
	lower := strings.ToLower(text)
	if strings.HasPrefix(lower, "@every") {
		rest := strings.TrimSpace(text[len("@every"):])
		if rest == "" {
			return nil, fmt.Errorf("cron: @every 缺少时间间隔")
		}
		duration, err := time.ParseDuration(rest)
		if err != nil || duration <= 0 {
			return nil, fmt.Errorf("cron: @every 的间隔 %q 无效", rest)
		}
		return &cronSpec{every: duration}, nil
	}

	aliases := map[string]string{
		"@yearly":   "0 0 0 1 1 *",
		"@annually": "0 0 0 1 1 *",
		"@monthly":  "0 0 0 1 * *",
		"@weekly":   "0 0 0 * * 0",
		"@daily":    "0 0 0 * * *",
		"@midnight": "0 0 0 * * *",
		"@hourly":   "0 0 * * * *",
	}
	replaced, ok := aliases[lower]
	if !ok {
		return nil, fmt.Errorf("cron: 不支持的描述符 %q", expr)
	}
	return parseCron(replaced)
}

// parseField 解析单个字段，返回匹配值集合以及该字段是否为通配符。
func parseField(field string, min, max int, names map[string]int, sunday7 bool) (map[int]bool, bool, error) {
	field = strings.TrimSpace(field)
	if field == "" {
		return nil, false, fmt.Errorf("字段不能为空")
	}
	wildcard := field == "*" || field == "?"
	result := make(map[int]bool)

	for _, part := range strings.Split(field, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, false, fmt.Errorf("存在空的列表项")
		}

		base := part
		step := 1
		hasStep := false
		if idx := strings.Index(part, "/"); idx >= 0 {
			base = strings.TrimSpace(part[:idx])
			stepText := strings.TrimSpace(part[idx+1:])
			parsed, err := strconv.Atoi(stepText)
			if err != nil || parsed <= 0 {
				return nil, false, fmt.Errorf("步长 %q 无效", stepText)
			}
			step = parsed
			hasStep = true
		}
		if base == "" {
			return nil, false, fmt.Errorf("步长前缺少取值")
		}

		start, end := 0, 0
		switch {
		case base == "*" || base == "?":
			start, end = min, max
		case strings.Contains(base, "-"):
			bounds := strings.SplitN(base, "-", 2)
			var err error
			if start, err = parseValue(bounds[0], names, min, max); err != nil {
				return nil, false, err
			}
			if end, err = parseValue(bounds[1], names, min, max); err != nil {
				return nil, false, err
			}
			if start > end {
				return nil, false, fmt.Errorf("范围 %q 的起始值大于结束值", base)
			}
		default:
			value, err := parseValue(base, names, min, max)
			if err != nil {
				return nil, false, err
			}
			start, end = value, value
			if hasStep {
				// “5/15” 表示从 5 开始、步长 15，直到字段上限。
				end = max
			}
		}

		for value := start; value <= end; value += step {
			result[value] = true
		}
	}

	if len(result) == 0 {
		return nil, false, fmt.Errorf("没有匹配到任何取值")
	}
	return result, wildcard, nil
}

// parseValue 把单个取值（数字或英文缩写）解析为整数。
func parseValue(text string, names map[string]int, min, max int) (int, error) {
	text = strings.TrimSpace(text)
	var value int
	if names != nil {
		if named, ok := names[strings.ToUpper(text)]; ok {
			return named, nil
		}
	}
	parsed, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("取值 %q 无效", text)
	}
	value = parsed
	if value < min || value > max {
		return 0, fmt.Errorf("取值 %d 超出范围 [%d, %d]", value, min, max)
	}
	return value, nil
}

func fieldError(name, field string, err error) error {
	return fmt.Errorf("cron: %s字段 %q 无效：%w", name, field, err)
}

// Next 返回 after 之后最近的一次触发时间；找不到时返回零值。
func (c *cronSpec) Next(after time.Time) time.Time {
	if c.every > 0 {
		return after.Add(c.every)
	}

	t := after.Truncate(time.Second).Add(time.Second)
	limit := after.AddDate(5, 0, 0)
	for t.Before(limit) {
		if !c.month[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !c.matchDay(t) {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !c.hour[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if !c.minute[t.Minute()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute()+1, 0, 0, t.Location())
			continue
		}
		if !c.second[t.Second()] {
			t = t.Add(time.Second)
			continue
		}
		return t
	}
	return time.Time{}
}

// matchDay 判断日期是否匹配；日与周同时受限时按“或”处理。
func (c *cronSpec) matchDay(t time.Time) bool {
	domOK := c.dom[t.Day()]
	dowOK := c.dow[int(t.Weekday())]
	if c.domWildcard && c.dowWildcard {
		return true
	}
	if c.domWildcard {
		return dowOK
	}
	if c.dowWildcard {
		return domOK
	}
	return domOK || dowOK
}
