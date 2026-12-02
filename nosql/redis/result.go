package redis

import (
	"fmt"
	"strconv"
)

// Result 包装 Redis 返回值，提供与 gvar.Var 类似的类型转换方法。
type Result struct {
	value any
}

// newResult 创建结果对象。
func newResult(value any) *Result {
	return &Result{value: value}
}

// Interface 返回原始值。
//
// 示例：
//
//	fmt.Printf("%#v\n", result.Interface())
func (r *Result) Interface() any {
	if r == nil {
		return nil
	}
	return r.value
}

// IsNil 返回结果是否为 nil。
//
// 示例：
//
//	if result.IsNil() {
//		fmt.Println("key 不存在")
//	}
func (r *Result) IsNil() bool {
	return r == nil || r.value == nil
}

// String 把结果转换为字符串。
//
// 示例：
//
//	value := result.String()
func (r *Result) String() string {
	if r == nil || r.value == nil {
		return ""
	}
	switch value := r.value.(type) {
	case string:
		return value
	case []byte:
		return string(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	default:
		return fmt.Sprint(value)
	}
}

// Bytes 把结果转换为字节切片。
//
// 示例：
//
//	data := result.Bytes()
func (r *Result) Bytes() []byte {
	if r == nil || r.value == nil {
		return nil
	}
	if data, ok := r.value.([]byte); ok {
		return data
	}
	return []byte(r.String())
}

// Int64 把结果转换为 int64，无法转换时返回 0。
//
// 示例：
//
//	count := result.Int64()
func (r *Result) Int64() int64 {
	if r == nil || r.value == nil {
		return 0
	}
	switch value := r.value.(type) {
	case int64:
		return value
	case int:
		return int64(value)
	case float64:
		return int64(value)
	case bool:
		if value {
			return 1
		}
		return 0
	case string:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		parsed, err := strconv.ParseInt(r.String(), 10, 64)
		if err != nil {
			return 0
		}
		return parsed
	}
}

// Int 把结果转换为 int。
//
// 示例：
//
//	count := result.Int()
func (r *Result) Int() int {
	return int(r.Int64())
}

// Float64 把结果转换为 float64，无法转换时返回 0。
//
// 示例：
//
//	score := result.Float64()
func (r *Result) Float64() float64 {
	if r == nil || r.value == nil {
		return 0
	}
	switch value := r.value.(type) {
	case float64:
		return value
	case int64:
		return float64(value)
	case string:
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return 0
		}
		return parsed
	default:
		parsed, err := strconv.ParseFloat(r.String(), 64)
		if err != nil {
			return 0
		}
		return parsed
	}
}

// Bool 把结果转换为布尔值。
//
// 字符串 "1"、"true"、"OK" 以及非 0 数字视为 true。
//
// 示例：
//
//	ok := result.Bool()
func (r *Result) Bool() bool {
	if r == nil || r.value == nil {
		return false
	}
	switch value := r.value.(type) {
	case bool:
		return value
	case int64:
		return value != 0
	case string:
		switch value {
		case "1", "true", "TRUE", "OK":
			return true
		default:
			return false
		}
	default:
		return false
	}
}

// Strings 把结果转换为字符串切片。
//
// 示例：
//
//	list := result.Strings()
func (r *Result) Strings() []string {
	values := r.Values()
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, value.String())
	}
	return result
}

// Int64s 把结果转换为 int64 切片。
//
// 示例：
//
//	list := result.Int64s()
func (r *Result) Int64s() []int64 {
	values := r.Values()
	result := make([]int64, 0, len(values))
	for _, value := range values {
		result = append(result, value.Int64())
	}
	return result
}

// Float64s 把结果转换为 float64 切片。
//
// 示例：
//
//	list := result.Float64s()
func (r *Result) Float64s() []float64 {
	values := r.Values()
	result := make([]float64, 0, len(values))
	for _, value := range values {
		result = append(result, value.Float64())
	}
	return result
}

// Values 把数组结果转换为 Result 切片。
//
// 示例：
//
//	for _, item := range result.Values() {
//		fmt.Println(item.String())
//	}
func (r *Result) Values() []*Result {
	if r == nil || r.value == nil {
		return nil
	}
	switch value := r.value.(type) {
	case []any:
		result := make([]*Result, 0, len(value))
		for _, item := range value {
			result = append(result, newResult(item))
		}
		return result
	case []string:
		result := make([]*Result, 0, len(value))
		for _, item := range value {
			result = append(result, newResult(item))
		}
		return result
	default:
		return []*Result{newResult(value)}
	}
}

// Map 把结果转换为 map[string]any。
//
// 对于 Redis 返回的扁平数组（如 HGETALL 的结果），会按相邻的键值对转换。
//
// 示例：
//
//	fields := result.Map()
func (r *Result) Map() map[string]any {
	if r == nil || r.value == nil {
		return nil
	}
	if value, ok := r.value.(map[string]any); ok {
		return value
	}
	values, ok := r.value.([]any)
	if !ok {
		return nil
	}
	result := make(map[string]any, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		result[fmt.Sprint(values[i])] = values[i+1]
	}
	return result
}

// MapStrStr 把结果转换为 map[string]string。
//
// 示例：
//
//	fields := result.MapStrStr()
func (r *Result) MapStrStr() map[string]string {
	m := r.Map()
	if m == nil {
		return nil
	}
	result := make(map[string]string, len(m))
	for key, value := range m {
		result[key] = fmt.Sprint(value)
	}
	return result
}
