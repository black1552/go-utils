package utils

import (
	"fmt"
	"strings"
	"time"
)

// 支持的常见时间字符串格式，供解析时依次尝试
var timeLayouts = []string{
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04",
	"2006-01-02 15:04:05 -0700",
	time.RFC3339,
	time.RFC3339Nano,
	"2006-01-02",
	"2006/01/02 15:04:05",
	"2006/01/02",
	"20060102150405",
	"20060102",
}

// NowTime 获取当前时间字符串
//
// 示例：
//
//	s := utils.NowTime() // 例如 "2026-11-28 21:30:00"
func NowTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// NowTimeUnix 获取当前时间戳
//
// 示例：
//
//	sec := utils.NowTimeUnix() // 例如 1795872600
func NowTimeUnix() int64 {
	return time.Now().Unix()
}

// NowTimeUnixMilli 获取当前时间戳毫秒
//
// 示例：
//
//	ms := utils.NowTimeUnixMilli() // 例如 1795872600123
func NowTimeUnixMilli() int64 {
	return time.Now().UnixMilli()
}

// NowTimeUnixNano 获取当前时间戳纳秒
//
// 示例：
//
//	ns := utils.NowTimeUnixNano() // 例如 1795872600123456789
func NowTimeUnixNano() int64 {
	return time.Now().UnixNano()
}

// AddTimeToString 返回当前时间增加指定时长后的时间字符串。
//
// 示例：
//
//	s := utils.AddTimeToString(2 * time.Hour) // 两小时后，如 "2026-11-28 23:30:00"
func AddTimeToString(duration time.Duration) string {
	return time.Now().Add(duration).Format("2006-01-02 15:04:05")
}

// SubTimeToString 返回当前时间减少指定时长后的时间字符串。
//
// 示例：
//
//	s := utils.SubTimeToString(90 * time.Minute) // 一个半小时前，如 "2026-11-28 20:00:00"
func SubTimeToString(duration time.Duration) string {
	return time.Now().Add(-duration).Format("2006-01-02 15:04:05")
}

// AddTimeToUnix 返回当前时间增加指定时长后的秒级时间戳。
//
// 示例：
//
//	sec := utils.AddTimeToUnix(24 * time.Hour) // 24 小时后的秒级时间戳
func AddTimeToUnix(duration time.Duration) int64 {
	return time.Now().Add(duration).Unix()
}

// SubTimeToUnix 返回当前时间减少指定时长后的秒级时间戳。
//
// 示例：
//
//	sec := utils.SubTimeToUnix(24 * time.Hour) // 24 小时前的秒级时间戳
func SubTimeToUnix(duration time.Duration) int64 {
	return time.Now().Add(-duration).Unix()
}

// AddTimeToUnixMilli 返回当前时间增加指定时长后的毫秒级时间戳。
//
// 示例：
//
//	ms := utils.AddTimeToUnixMilli(time.Hour) // 1 小时后的毫秒级时间戳
func AddTimeToUnixMilli(duration time.Duration) int64 {
	return time.Now().Add(duration).UnixMilli()
}

// SubTimeToUnixMilli 返回当前时间减少指定时长后的毫秒级时间戳。
//
// 示例：
//
//	ms := utils.SubTimeToUnixMilli(time.Hour) // 1 小时前的毫秒级时间戳
func SubTimeToUnixMilli(duration time.Duration) int64 {
	return time.Now().Add(-duration).UnixMilli()
}

// AddTimeToUnixNano 返回当前时间增加指定时长后的纳秒级时间戳。
//
// 示例：
//
//	ns := utils.AddTimeToUnixNano(time.Second) // 1 秒后的纳秒级时间戳
func AddTimeToUnixNano(duration time.Duration) int64 {
	return time.Now().Add(duration).UnixNano()
}

// SubTimeToUnixNano 返回当前时间减少指定时长后的纳秒级时间戳。
//
// 示例：
//
//	ns := utils.SubTimeToUnixNano(time.Second) // 1 秒前的纳秒级时间戳
func SubTimeToUnixNano(duration time.Duration) int64 {
	return time.Now().Add(-duration).UnixNano()
}

// NowDate 获取当前日期字符串，格式：2006-01-02
//
// 示例：
//
//	s := utils.NowDate() // 例如 "2026-11-28"
func NowDate() string {
	return time.Now().Format("2006-01-02")
}

// NowDateCompact 获取当前日期紧凑字符串，格式：20060102
//
// 示例：
//
//	s := utils.NowDateCompact() // 例如 "20261128"
func NowDateCompact() string {
	return time.Now().Format("20060102")
}

// NowTimeMilli 获取当前时间字符串（含毫秒），格式：2006-01-02 15:04:05.000
//
// 示例：
//
//	s := utils.NowTimeMilli() // 例如 "2026-11-28 21:30:11.123"
func NowTimeMilli() string {
	return time.Now().Format("2006-01-02 15:04:05.000")
}

// FormatTime 将时间格式化为字符串，格式：2006-01-02 15:04:05
//
// 示例：
//
//	s := utils.FormatTime(time.Date(2026, 11, 28, 21, 30, 0, 0, time.Local)) // "2026-11-28 21:30:00"
func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

// FormatTimeLayout 按指定布局将时间格式化为字符串
//
// 示例：
//
//	s := utils.FormatTimeLayout(time.Now(), "20060102") // 例如 "20261128"
func FormatTimeLayout(t time.Time, layout string) string {
	return t.Format(layout)
}

// ParseToTime 解析时间字符串，支持多种常见格式（见 timeLayouts）
//
// 示例：
//
//	t, err := utils.ParseToTime("2026-11-28 10:00:00") // 也可传 "2026/11/28" 或 "20261128"
func ParseToTime(str string) (time.Time, error) {
	str = strings.TrimSpace(str)
	for _, layout := range timeLayouts {
		if t, err := time.ParseInLocation(layout, str, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间字符串：%s", str)
}

// ParseStringToUnix 将时间字符串解析为秒级时间戳
//
// 示例：
//
//	sec, err := utils.ParseStringToUnix("2026-11-28 21:30:00") // 1795872600
func ParseStringToUnix(str string) (int64, error) {
	t, err := ParseToTime(str)
	if err != nil {
		return 0, err
	}
	return t.Unix(), nil
}

// UnixToString 将秒级时间戳转换为时间字符串
//
// 示例：
//
//	s := utils.UnixToString(1795872600) // "2026-11-28 21:30:00"
func UnixToString(sec int64) string {
	return time.Unix(sec, 0).Format("2006-01-02 15:04:05")
}

// UnixMilliToString 将毫秒级时间戳转换为时间字符串
//
// 示例：
//
//	s := utils.UnixMilliToString(1795872600000) // "2026-11-28 21:30:00"
func UnixMilliToString(ms int64) string {
	return time.UnixMilli(ms).Format("2006-01-02 15:04:05")
}

// UnixNanoToString 将纳秒级时间戳转换为时间字符串
//
// 示例：
//
//	s := utils.UnixNanoToString(1795872600000000000) // "2026-11-28 21:30:00"
func UnixNanoToString(ns int64) string {
	return time.Unix(0, ns).Format("2006-01-02 15:04:05")
}

// TodayStart 获取今天零点时间
//
// 示例：
//
//	t := utils.TodayStart() // 当天 00:00:00
func TodayStart() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

// TodayEnd 获取今天最后一刻（23:59:59）时间
//
// 示例：
//
//	t := utils.TodayEnd() // 当天 23:59:59.999999999
func TodayEnd() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, int(time.Second-time.Nanosecond), now.Location())
}

// WeekStart 获取本周一零点时间（周一为一周起点）
//
// 示例：
//
//	t := utils.WeekStart() // 如 2026-11-23 00:00:00（周一）
func WeekStart() time.Time {
	now := time.Now()
	offset := (int(now.Weekday()) + 6) % 7
	return time.Date(now.Year(), now.Month(), now.Day()-offset, 0, 0, 0, 0, now.Location())
}

// MonthStart 获取本月第一天零点时间
//
// 示例：
//
//	t := utils.MonthStart() // 如 2026-11-01 00:00:00
func MonthStart() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
}

// MonthEnd 获取本月最后一天最后一刻时间
//
// 示例：
//
//	t := utils.MonthEnd() // 如 2026-11-30 23:59:59.999999999
func MonthEnd() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, now.Location()).Add(-time.Nanosecond)
}

// BetweenTimes 计算两个时间字符串的间隔时长
//
// 示例：
//
//	d, err := utils.BetweenTimes("2026-11-01", "2026-11-28") // 648h0m0s
func BetweenTimes(startStr, endStr string) (time.Duration, error) {
	start, err := ParseToTime(startStr)
	if err != nil {
		return 0, fmt.Errorf("解析起始时间失败：%s", err)
	}
	end, err := ParseToTime(endStr)
	if err != nil {
		return 0, fmt.Errorf("解析结束时间失败：%s", err)
	}
	return end.Sub(start), nil
}

// IsExpired 判断秒级时间戳是否已过期
//
// 示例：
//
//	ok := utils.IsExpired(1795872600) // 该时刻已过则为 true
func IsExpired(unixSec int64) bool {
	return time.Now().Unix() > unixSec
}

// IsLeapYear 判断指定年份是否为闰年
//
// 示例：
//
//	ok := utils.IsLeapYear(2028) // true
func IsLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

// DaysInMonth 返回指定年月的天数
//
// 示例：
//
//	n := utils.DaysInMonth(2026, time.November) // 30
func DaysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
}

// HumanizeDuration 将时长转换为中文可读字符串，如：1天2小时3分钟4秒
//
// 示例：
//
//	s := utils.HumanizeDuration(26*time.Hour + 3*time.Minute + 4*time.Second) // "1天2小时3分钟4秒"
func HumanizeDuration(d time.Duration) string {
	if d < 0 {
		d = -d
	}
	if d < time.Second {
		return fmt.Sprintf("%d毫秒", d.Milliseconds())
	}
	totalSec := int64(d.Seconds())
	days := totalSec / 86400
	hours := totalSec % 86400 / 3600
	minutes := totalSec % 3600 / 60
	seconds := totalSec % 60

	var sb strings.Builder
	if days > 0 {
		sb.WriteString(fmt.Sprintf("%d天", days))
	}
	if hours > 0 {
		sb.WriteString(fmt.Sprintf("%d小时", hours))
	}
	if minutes > 0 {
		sb.WriteString(fmt.Sprintf("%d分钟", minutes))
	}
	if seconds > 0 || sb.Len() == 0 {
		sb.WriteString(fmt.Sprintf("%d秒", seconds))
	}
	return sb.String()
}

// TimeRoam 时间漫游：以指定时间字符串为基准，按偏移量前后漫游，返回新的时间字符串（正数向后，负数向前）
//
// 示例：
//
//	s, err := utils.TimeRoam("2026-11-28 10:00:00", 2*time.Hour) // "2026-11-28 12:00:00"
func TimeRoam(baseTime string, offset time.Duration) (string, error) {
	t, err := ParseToTime(baseTime)
	if err != nil {
		return "", err
	}
	return t.Add(offset).Format("2006-01-02 15:04:05"), nil
}

// RoamDays 日期漫游：以指定日期字符串为基准，前后漫游 N 天，返回新的时间字符串（正数向后，负数向前）
//
// 示例：
//
//	s, err := utils.RoamDays("2026-11-28 10:00:00", -7) // "2026-11-21 10:00:00"
func RoamDays(baseTime string, days int) (string, error) {
	t, err := ParseToTime(baseTime)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, 0, days).Format("2006-01-02 15:04:05"), nil
}

// RoamMonths 月份漫游：以指定日期字符串为基准，前后漫游 N 个月，返回新的时间字符串（正数向后，负数向前）
// 注意：若目标月份无对应日期，将顺延至下月初（如 1月31日漫游1个月 -> 3月3日）
//
// 示例：
//
//	s, err := utils.RoamMonths("2026-01-31 10:00:00", 1) // "2026-03-03 10:00:00"
func RoamMonths(baseTime string, months int) (string, error) {
	t, err := ParseToTime(baseTime)
	if err != nil {
		return "", err
	}
	return t.AddDate(0, months, 0).Format("2006-01-02 15:04:05"), nil
}

// daysDiff 计算两个时间归一化到零点后的日历天数差（b - a）
func daysDiff(a, b time.Time) int {
	ya, ma, da := a.Date()
	yb, mb, db := b.Date()
	return int(time.Date(yb, mb, db, 0, 0, 0, 0, time.Local).Sub(time.Date(ya, ma, da, 0, 0, 0, 0, time.Local)).Hours() / 24)
}

// DaysDiff 计算两个日期字符串的天数差（参考值：date2 - date1，date1 晚于 date2 时为负数）
//
// 示例：
//
//	d, err := utils.DaysDiff("2026-11-01", "2026-11-28") // 27
func DaysDiff(date1, date2 string) (int, error) {
	t1, err := ParseToTime(date1)
	if err != nil {
		return 0, fmt.Errorf("解析日期一失败：%s", err)
	}
	t2, err := ParseToTime(date2)
	if err != nil {
		return 0, fmt.Errorf("解析日期二失败：%s", err)
	}
	return daysDiff(t1, t2), nil
}

// DaysDiffAbs 计算两个日期字符串的天数差（绝对值，与传入顺序无关）
//
// 示例：
//
//	d, err := utils.DaysDiffAbs("2026-11-28", "2026-11-01") // 27
func DaysDiffAbs(date1, date2 string) (int, error) {
	diff, err := DaysDiff(date1, date2)
	if err != nil {
		return 0, err
	}
	if diff < 0 {
		diff = -diff
	}
	return diff, nil
}

// DaysFromNow 计算指定日期距今天的天数（参考值：未来为正，过去为负）
//
// 示例：
//
//	d, err := utils.DaysFromNow("2026-12-05") // 未来为正，如 7
func DaysFromNow(date string) (int, error) {
	return DaysDiff(NowDate(), date)
}

// AddDaysToString 当日天数增加 N 天，返回得到的日期字符串，格式：2006-01-02
//
// 示例：
//
//	s := utils.AddDaysToString(7) // 如 "2026-12-05"
func AddDaysToString(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}

// SubDaysToString 当日天数减少 N 天，返回得到的日期字符串，格式：2006-01-02
//
// 示例：
//
//	s := utils.SubDaysToString(7) // 如 "2026-11-21"
func SubDaysToString(days int) string {
	return time.Now().AddDate(0, 0, -days).Format("2006-01-02")
}

// AddDaysToTime 当日天数增加 N 天，返回得到的日期时间字符串，格式：2006-01-02 15:04:05
//
// 示例：
//
//	s := utils.AddDaysToTime(7) // 如 "2026-12-05 21:30:00"
func AddDaysToTime(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02 15:04:05")
}

// SubDaysToTime 当日天数减少 N 天，返回得到的日期时间字符串，格式：2006-01-02 15:04:05
//
// 示例：
//
//	s := utils.SubDaysToTime(7) // 如 "2026-11-21 21:30:00"
func SubDaysToTime(days int) string {
	return time.Now().AddDate(0, 0, -days).Format("2006-01-02 15:04:05")
}
