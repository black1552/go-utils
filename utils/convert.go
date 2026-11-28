package utils

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// 本文件提供与 GoFrame gconv 用法一致的类型转换工具。
// 为避免与业务代码中的通用名称（如 String、Map、Struct）冲突，
// 所有导出函数统一使用 Conv 前缀。
//
// 主要约定：
//   - nil、指针、接口会被自动解包；nil 转换为对应类型的零值；
//   - 字符串转整数支持十进制、十六进制（0x 前缀）与小数写法（1.9 转为 1）；
//   - 字符串转布尔时，""、"0"、"no"、"off"、"false" 视为 false，其余非空字符串视为 true；
//   - []byte 与数值互转时按小端序（little-endian）处理；
//   - map 与 struct 互转时，键名按 gconv 标签、json 标签、字段名的顺序依次匹配，大小写不敏感。
//
// 与 gconv 的已知差异：
//   - ConvUint64 遇到负数返回 0，而不是回绕为最大无符号数；
//   - ConvInts 等切片转换会对字符串元素逐个转换（如 [1,"2"] 得到 [1,2]），
//     而不是严格按 JSON 类型解码。

const (
	// convDefaultTimeLayout 是 ConvString 格式化 time.Time 时使用的默认布局。
	convDefaultTimeLayout = "2006-01-02 15:04:05"
)

// convTimeLayouts 是 ConvTime 在没有指定格式时依次尝试的时间布局。
var convTimeLayouts = []string{
	convDefaultTimeLayout,
	"2006-01-02 15:04:05.000",
	"2006-01-02 15:04",
	"2006-01-02",
	"2006/01/02 15:04:05",
	"2006/01/02",
	"20060102150405",
	"20060102",
	time.RFC3339Nano,
	time.RFC3339,
	time.RFC1123Z,
	time.RFC1123,
	time.RFC822,
	time.Kitchen,
	"15:04:05",
}

// ConvString 将任意值转换为字符串。
//
// 转换规则：
//   - nil 转换为空字符串；
//   - 基础类型使用 strconv 格式化，浮点类型不保留多余的尾随零；
//   - []byte 直接转为字符串；
//   - time.Time 使用其 String() 方法，零值时间返回空字符串；
//   - 实现了 fmt.Stringer 的类型调用 String() 方法；
//   - 其余类型（结构体、map、切片等）使用 JSON 序列化，失败时退回 fmt.Sprint。
//
// 示例：
//
//	s := utils.ConvString(42) // "42"
func ConvString(v any) string {
	v = convIndirect(v)
	if convIsNil(v) {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []byte:
		return string(val)
	case bool:
		return strconv.FormatBool(val)
	case int:
		return strconv.Itoa(val)
	case int8:
		return strconv.FormatInt(int64(val), 10)
	case int16:
		return strconv.FormatInt(int64(val), 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case int64:
		return strconv.FormatInt(val, 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint8:
		return strconv.FormatUint(uint64(val), 10)
	case uint16:
		return strconv.FormatUint(uint64(val), 10)
	case uint32:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	case float32:
		return strconv.FormatFloat(float64(val), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case time.Time:
		if val.IsZero() {
			return ""
		}
		return val.String()
	case fmt.Stringer:
		return val.String()
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String:
		return rv.String()
	case reflect.Bool:
		return strconv.FormatBool(rv.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(rv.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return strconv.FormatUint(rv.Uint(), 10)
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(rv.Float(), 'f', -1, 64)
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return string(rv.Bytes())
		}
		return convJSONString(v)
	default:
		// 结构体、map、切片等复杂类型使用 JSON 序列化。
		return convJSONString(v)
	}
}

// convJSONString 使用 JSON 序列化任意值，失败时退回 fmt.Sprint。
func convJSONString(v any) string {
	if content, err := json.Marshal(v); err == nil {
		return string(content)
	}
	return fmt.Sprint(v)
}

// ConvBool 将任意值转换为布尔值。
//
// 转换规则：
//   - 字符串先尝试 strconv.ParseBool，再按空串、"0"、"no"、"off"、"false" 视为 false；
//   - 数值非零为 true；
//   - 切片、数组、map 非空为 true；
//   - 非零结构体为 true；
//   - nil 为 false。
//
// 示例：
//
//	b := utils.ConvBool("off") // false
func ConvBool(v any) bool {
	v = convIndirect(v)
	if convIsNil(v) {
		return false
	}
	switch val := v.(type) {
	case bool:
		return val
	case string:
		return convStringToBool(val)
	case []byte:
		return convStringToBool(string(val))
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Bool:
		return rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() != 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() != 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() != 0
	case reflect.Slice, reflect.Array, reflect.Map:
		return rv.Len() != 0
	case reflect.Struct:
		return true
	default:
		return convStringToBool(ConvString(v))
	}
}

// ConvInt 将任意值转换为 int。
//
// 示例：
//
//	n := utils.ConvInt("42") // 42
func ConvInt(v any) int {
	return int(ConvInt64(v))
}

// ConvInt8 将任意值转换为 int8。
//
// 示例：
//
//	n := utils.ConvInt8("0x1F") // 31
func ConvInt8(v any) int8 {
	return int8(ConvInt64(v))
}

// ConvInt16 将任意值转换为 int16。
//
// 示例：
//
//	n := utils.ConvInt16("1.9") // 1
func ConvInt16(v any) int16 {
	return int16(ConvInt64(v))
}

// ConvInt32 将任意值转换为 int32。
//
// 示例：
//
//	n := utils.ConvInt32("123") // 123
func ConvInt32(v any) int32 {
	return int32(ConvInt64(v))
}

// ConvInt64 将任意值转换为 int64。
//
// 转换规则：
//   - 字符串支持十进制、十六进制（0x/0X 前缀）与小数写法，小数部分被截断；
//   - []byte 按小端序解读；
//   - 布尔值 true 转为 1，false 转为 0；
//   - 无法转换时返回 0。
//
// 示例：
//
//	n := utils.ConvInt64("0x1F") // 31
func ConvInt64(v any) int64 {
	v = convIndirect(v)
	if convIsNil(v) {
		return 0
	}
	if val, ok := v.(int64); ok {
		return val
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return int64(rv.Uint())
	case reflect.Float32, reflect.Float64:
		return int64(rv.Float())
	case reflect.Bool:
		if rv.Bool() {
			return 1
		}
		return 0
	case reflect.String:
		return convStringToInt64(rv.String())
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return int64(convBytesToUint64(rv.Bytes()))
		}
		return 0
	case reflect.Array:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			data := make([]byte, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				data[i] = byte(rv.Index(i).Uint())
			}
			return int64(convBytesToUint64(data))
		}
		return 0
	default:
		return 0
	}
}

// ConvUint 将任意值转换为 uint。
//
// 示例：
//
//	n := utils.ConvUint("42") // 42
func ConvUint(v any) uint {
	return uint(ConvUint64(v))
}

// ConvUint8 将任意值转换为 uint8。
//
// 示例：
//
//	n := utils.ConvUint8(255) // 255
func ConvUint8(v any) uint8 {
	return uint8(ConvUint64(v))
}

// ConvUint16 将任意值转换为 uint16。
//
// 示例：
//
//	n := utils.ConvUint16("65535") // 65535
func ConvUint16(v any) uint16 {
	return uint16(ConvUint64(v))
}

// ConvUint32 将任意值转换为 uint32。
//
// 示例：
//
//	n := utils.ConvUint32("100") // 100
func ConvUint32(v any) uint32 {
	return uint32(ConvUint64(v))
}

// ConvUint64 将任意值转换为 uint64。
//
// 与 gconv 不同的是，负数转换失败时返回 0，而不是回绕成一个极大的无符号数。
//
// 示例：
//
//	n := utils.ConvUint64("-1") // 0
func ConvUint64(v any) uint64 {
	v = convIndirect(v)
	if convIsNil(v) {
		return 0
	}
	if val, ok := v.(uint64); ok {
		return val
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if n := rv.Int(); n >= 0 {
			return uint64(n)
		}
		return 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint()
	case reflect.Float32, reflect.Float64:
		if f := rv.Float(); f >= 0 {
			return uint64(f)
		}
		return 0
	case reflect.Bool:
		if rv.Bool() {
			return 1
		}
		return 0
	case reflect.String:
		return convStringToUint64(rv.String())
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return convBytesToUint64(rv.Bytes())
		}
		return 0
	default:
		return 0
	}
}

// ConvFloat32 将任意值转换为 float32。
//
// 示例：
//
//	f := utils.ConvFloat32("3.14") // 3.14
func ConvFloat32(v any) float32 {
	return float32(ConvFloat64(v))
}

// ConvFloat64 将任意值转换为 float64。
//
// 字符串按 strconv.ParseFloat 解析，无法解析时返回 0；
// []byte 按小端序解读为 float64。
//
// 示例：
//
//	f := utils.ConvFloat64("2.5") // 2.5
func ConvFloat64(v any) float64 {
	v = convIndirect(v)
	if convIsNil(v) {
		return 0
	}
	if val, ok := v.(float64); ok {
		return val
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Float32, reflect.Float64:
		return rv.Float()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return float64(rv.Uint())
	case reflect.Bool:
		if rv.Bool() {
			return 1
		}
		return 0
	case reflect.String:
		if f, err := strconv.ParseFloat(strings.TrimSpace(rv.String()), 64); err == nil {
			return f
		}
		return 0
	case reflect.Slice:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return math.Float64frombits(convBytesToUint64(rv.Bytes()))
		}
		return 0
	default:
		return 0
	}
}

// ConvByte 将任意值转换为 byte（uint8）。
//
// 示例：
//
//	b := utils.ConvByte("65") // 65
func ConvByte(v any) byte {
	return ConvUint8(v)
}

// ConvBytes 将任意值转换为 []byte。
//
// 字符串与 []byte 直接转换，其余类型先转换为字符串再取字节。
// 注意：数值会按十进制字符串处理，与 gconv 的二进制编码不同。
//
// 示例：
//
//	b := utils.ConvBytes("abc") // []byte("abc")
func ConvBytes(v any) []byte {
	v = convIndirect(v)
	if convIsNil(v) {
		return nil
	}
	switch val := v.(type) {
	case []byte:
		return val
	case string:
		return []byte(val)
	}
	return []byte(ConvString(v))
}

// ConvRunes 将任意值转换为 []rune。
//
// 示例：
//
//	r := utils.ConvRunes("你好") // []rune("你好")
func ConvRunes(v any) []rune {
	v = convIndirect(v)
	if convIsNil(v) {
		return nil
	}
	if val, ok := v.([]rune); ok {
		return val
	}
	return []rune(ConvString(v))
}

// ConvTime 将任意值转换为 time.Time。
//
// 参数 format 可选，用于指定解析字符串的布局，按顺序尝试并返回第一个匹配的结果。
// 未指定格式时按内置布局列表依次尝试；数值（或纯数字字符串）按时间戳处理，
// 并根据数值大小自动识别秒、毫秒与纳秒。
// 解析失败返回零值时间。
//
// 示例：
//
//	t := utils.ConvTime("2026-11-28 10:00:00")
//	t2 := utils.ConvTime("28/11/2026", "02/01/2006")
func ConvTime(v any, format ...string) time.Time {
	v = convIndirect(v)
	if convIsNil(v) {
		return time.Time{}
	}
	if t, ok := v.(time.Time); ok {
		return t
	}
	if len(format) > 0 {
		s := ConvString(v)
		for _, layout := range format {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return t
			}
		}
		return time.Time{}
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return convTimeFromUnix(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return convTimeFromUnix(int64(rv.Uint()))
	case reflect.Float32, reflect.Float64:
		return convTimeFromUnix(int64(rv.Float()))
	case reflect.String:
		return convStringToTime(rv.String())
	default:
		return convStringToTime(ConvString(v))
	}
}

// ConvDuration 将任意值转换为 time.Duration。
//
// 字符串使用 time.ParseDuration 解析（如 "1h30m"）；
// 纯数字按纳秒处理，与 gconv 保持一致。
//
// 示例：
//
//	d := utils.ConvDuration("1h30m") // 1h30m0s
func ConvDuration(v any) time.Duration {
	v = convIndirect(v)
	if convIsNil(v) {
		return 0
	}
	if val, ok := v.(time.Duration); ok {
		return val
	}
	s := ConvString(v)
	if d, err := time.ParseDuration(s); err == nil {
		return d
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Duration(n)
	}
	return 0
}

// ConvSliceAny 将任意值转换为 []any。
//
// 字符串/[]byte 内容为 JSON 数组时会被解析；
// 切片与数组按元素展开；其他非空值包装为单元素切片。
//
// 示例：
//
//	items := utils.ConvSliceAny([]int{1, 2, 3}) // []any{1, 2, 3}
func ConvSliceAny(v any) []any {
	if convIsNil(v) {
		return nil
	}
	if items, ok := convJSONSliceValues(v); ok {
		return items
	}
	if values, ok := convSliceValues(v); ok {
		return values
	}
	return []any{v}
}

// ConvInterfaces 是 ConvSliceAny 的别名。
//
// 示例：
//
//	items := utils.ConvInterfaces([]string{"a", "b"}) // []any{"a", "b"}
func ConvInterfaces(v any) []any {
	return ConvSliceAny(v)
}

// ConvStrings 将任意值转换为 []string。
//
// 字符串内容为 JSON 数组时会被解析；空字符串返回空切片；
// 切片与数组按元素逐个转换；其他值包装为单元素切片。
//
// 示例：
//
//	ss := utils.ConvStrings([]any{1, 2}) // []string{"1", "2"}
func ConvStrings(v any) []string {
	return convSliceOf(v, ConvString)
}

// ConvInts 将任意值转换为 []int。
//
// 示例：
//
//	ns := utils.ConvInts(`[1,"2",3]`) // []int{1, 2, 3}
func ConvInts(v any) []int {
	return convSliceOf(v, ConvInt)
}

// ConvInt32s 将任意值转换为 []int32。
//
// 示例：
//
//	ns := utils.ConvInt32s([]any{"1", 2}) // []int32{1, 2}
func ConvInt32s(v any) []int32 {
	return convSliceOf(v, ConvInt32)
}

// ConvInt64s 将任意值转换为 []int64。
//
// 示例：
//
//	ns := utils.ConvInt64s([]any{"0x1F", 2}) // []int64{31, 2}
func ConvInt64s(v any) []int64 {
	return convSliceOf(v, ConvInt64)
}

// ConvUints 将任意值转换为 []uint。
//
// 示例：
//
//	ns := utils.ConvUints([]any{1, "2"}) // []uint{1, 2}
func ConvUints(v any) []uint {
	return convSliceOf(v, ConvUint)
}

// ConvUint32s 将任意值转换为 []uint32。
//
// 示例：
//
//	ns := utils.ConvUint32s([]any{1, "2"}) // []uint32{1, 2}
func ConvUint32s(v any) []uint32 {
	return convSliceOf(v, ConvUint32)
}

// ConvUint64s 将任意值转换为 []uint64。
//
// 示例：
//
//	ns := utils.ConvUint64s([]any{"3", 4}) // []uint64{3, 4}
func ConvUint64s(v any) []uint64 {
	return convSliceOf(v, ConvUint64)
}

// ConvFloats 将任意值转换为 []float64。
//
// 示例：
//
//	fs := utils.ConvFloats([]any{1, "2.5"}) // []float64{1, 2.5}
func ConvFloats(v any) []float64 {
	return convSliceOf(v, ConvFloat64)
}

// ConvFloat32s 将任意值转换为 []float32。
//
// 示例：
//
//	fs := utils.ConvFloat32s([]any{1, "2.5"}) // []float32{1, 2.5}
func ConvFloat32s(v any) []float32 {
	return convSliceOf(v, ConvFloat32)
}

// ConvFloat64s 将任意值转换为 []float64。
//
// 示例：
//
//	fs := utils.ConvFloat64s(`[1, 2.5]`) // []float64{1, 2.5}
func ConvFloat64s(v any) []float64 {
	return convSliceOf(v, ConvFloat64)
}

// ConvBools 将任意值转换为 []bool。
//
// 示例：
//
//	bs := utils.ConvBools([]any{"true", "off", 1}) // []bool{true, false, true}
func ConvBools(v any) []bool {
	return convSliceOf(v, ConvBool)
}

// ConvMap 将任意值转换为 map[string]any。
//
// 支持 map、结构体以及 JSON 对象格式的字符串/[]byte，
// 其他类型返回 nil。结构体的键名优先取 gconv 标签，其次 json 标签，最后字段名。
//
// 示例：
//
//	m := utils.ConvMap(`{"name":"张三"}`) // map[string]any{"name":"张三"}
func ConvMap(v any) map[string]any {
	return convToMap(v, false)
}

// ConvMapDeep 与 ConvMap 相同，但会把嵌套的结构体、map 递归转换为 map[string]any。
//
// 示例：
//
//	m := utils.ConvMapDeep(struct{ Name string }{Name: "张三"}) // map[string]any{"Name":"张三"}
func ConvMapDeep(v any) map[string]any {
	return convToMap(v, true)
}

// ConvMapStrStr 将任意值转换为 map[string]string，值通过 ConvString 转换。
//
// 示例：
//
//	m := utils.ConvMapStrStr(map[string]any{"age": 30}) // map[string]string{"age": "30"}
func ConvMapStrStr(v any) map[string]string {
	m := ConvMap(v)
	if m == nil {
		return nil
	}
	result := make(map[string]string, len(m))
	for k, val := range m {
		result[k] = ConvString(val)
	}
	return result
}

// ConvMapStrStrDeep 与 ConvMapStrStr 相同，但会先递归展开嵌套结构。
//
// 示例：
//
//	m := utils.ConvMapStrStrDeep(struct{ Name string }{Name: "张三"}) // map[string]string{"Name": "张三"}
func ConvMapStrStrDeep(v any) map[string]string {
	m := ConvMapDeep(v)
	if m == nil {
		return nil
	}
	result := make(map[string]string, len(m))
	for k, val := range m {
		result[k] = ConvString(val)
	}
	return result
}

// ConvMaps 将任意值转换为 []map[string]any。
//
// 字符串/[]byte 内容为 JSON 数组时会被解析，切片中的每个元素都会转换为 map，
// 无法转换为 map 的元素会被忽略。
//
// 示例：
//
//	ms := utils.ConvMaps([]any{map[string]any{"a": 1}}) // []map[string]any{{"a": 1}}
func ConvMaps(v any) []map[string]any {
	if convIsNil(v) {
		return nil
	}
	items, ok := convToSliceAny(v)
	if !ok {
		return nil
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if m := ConvMapDeep(item); m != nil {
			result = append(result, m)
		}
	}
	return result
}

// ConvMapToMap 将 from 转换为 map 并赋值给 to（to 必须是指向 map 的指针）。
//
// 示例：
//
//	var m map[string]int
//	_ = utils.ConvMapToMap(map[string]any{"a": 1}, &m)
func ConvMapToMap(from any, to any) error {
	rv := reflect.ValueOf(to)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("utils.ConvMapToMap: 目标参数必须是非 nil 的 map 指针")
	}
	if rv.Elem().Kind() != reflect.Map {
		return fmt.Errorf("utils.ConvMapToMap: 目标参数必须指向 map，当前为 %s", rv.Elem().Type())
	}
	m := ConvMapDeep(from)
	if m == nil {
		return nil
	}
	rv.Elem().Set(convToType(m, rv.Elem().Type()))
	return nil
}

// ConvStruct 将 params 的键值映射到 pointer 指向的结构体字段。
//
// params 可以是 map、结构体或其 JSON 字符串/[]byte；
// pointer 必须是非 nil 的结构体指针（也支持 **结构体）。
// 字段匹配时键名大小写不敏感，优先级为 gconv 标签、json 标签、字段名；
// params 中不存在的字段会保留 pointer 原有的值。
//
// 示例：
//
//	var u struct{ Name string }
//	_ = utils.ConvStruct(map[string]any{"name": "张三"}, &u)
func ConvStruct(params any, pointer any) error {
	rv := reflect.ValueOf(pointer)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("utils.ConvStruct: 目标参数必须是非 nil 的结构体指针")
	}
	dst := rv.Elem()
	if dst.Kind() != reflect.Struct {
		return fmt.Errorf("utils.ConvStruct: 目标参数必须指向结构体，当前为 %s", dst.Type())
	}
	return convAssign(params, dst)
}

// ConvStructs 将 params 转换为结构体切片并赋值给 pointer。
//
// params 可以是切片、数组或其 JSON 数组字符串/[]byte；
// pointer 必须是非 nil 的切片指针，元素类型可以是结构体或结构体指针。
//
// 示例：
//
//	var us []struct{ Name string }
//	_ = utils.ConvStructs([]any{map[string]any{"name": "张三"}}, &us)
func ConvStructs(params any, pointer any) error {
	rv := reflect.ValueOf(pointer)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("utils.ConvStructs: 目标参数必须是非 nil 的切片指针")
	}
	sliceVal := rv.Elem()
	if sliceVal.Kind() != reflect.Slice {
		return fmt.Errorf("utils.ConvStructs: 目标参数必须指向切片，当前为 %s", sliceVal.Type())
	}
	items, ok := convToSliceAny(params)
	if !ok {
		items = nil
	}
	elemType := sliceVal.Type().Elem()
	result := reflect.MakeSlice(sliceVal.Type(), len(items), len(items))
	for i, item := range items {
		if convIsNil(item) {
			continue
		}
		if elemType.Kind() == reflect.Pointer {
			ptr := reflect.New(elemType.Elem())
			if err := convAssign(item, ptr.Elem()); err != nil {
				return err
			}
			result.Index(i).Set(ptr)
			continue
		}
		if err := convAssign(item, result.Index(i)); err != nil {
			return err
		}
	}
	sliceVal.Set(result)
	return nil
}

// ConvScan 根据 pointer 的实际类型自动转换 params。
//
// 支持基础类型、结构体、切片、map 以及它们的指针，
// 是 ConvStruct 与 ConvStructs 的通用入口。
//
// 示例：
//
//	var n int
//	_ = utils.ConvScan("42", &n)
func ConvScan(params any, pointer any) error {
	rv := reflect.ValueOf(pointer)
	if !rv.IsValid() || rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("utils.ConvScan: 目标参数必须是非 nil 指针")
	}
	dst := rv.Elem()
	switch dst.Kind() {
	case reflect.Slice:
		if dst.Type().Elem().Kind() == reflect.Uint8 {
			dst.Set(convToType(params, dst.Type()))
			return nil
		}
		return ConvStructs(params, pointer)
	case reflect.Map:
		dst.Set(convToType(params, dst.Type()))
		return nil
	default:
		return convAssign(params, dst)
	}
}

// ---------- 内部辅助函数 ----------

// convIndirect 递归解引用指针与接口，返回最终的值；遇到 nil 返回 nil。
func convIndirect(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() {
		return nil
	}
	return rv.Interface()
}

// convIsNil 判断值是否为 nil，统一委托给 IsNilValue，保持整个包的判空规则一致。
func convIsNil(v any) bool {
	return IsNilValue(v)
}

// convStringToBool 按 gconv 规则把字符串解析为布尔值。
func convStringToBool(s string) bool {
	if parsed, err := strconv.ParseBool(s); err == nil {
		return parsed
	}
	switch strings.ToLower(s) {
	case "", "0", "no", "off", "false":
		return false
	}
	return true
}

// convStringToInt64 解析字符串为 int64，支持符号、十六进制与小数。
func convStringToInt64(s string) int64 {
	isMinus := false
	if len(s) > 0 {
		switch s[0] {
		case '-':
			isMinus = true
			s = s[1:]
		case '+':
			s = s[1:]
		}
	}
	// 十六进制。
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		if v, err := strconv.ParseInt(s[2:], 16, 64); err == nil {
			if isMinus {
				return -v
			}
			return v
		}
	}
	// 十进制。
	if v, err := strconv.ParseInt(s, 10, 64); err == nil {
		if isMinus {
			return -v
		}
		return v
	}
	// 小数。
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		if math.IsNaN(f) {
			return 0
		}
		if isMinus {
			return -int64(f)
		}
		return int64(f)
	}
	return 0
}

// convStringToUint64 解析字符串为 uint64，支持十六进制与小数，负数返回 0。
func convStringToUint64(s string) uint64 {
	s = strings.TrimPrefix(s, "+")
	if n, err := strconv.ParseUint(s, 10, 64); err == nil {
		return n
	}
	if len(s) > 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		if n, err := strconv.ParseUint(s[2:], 16, 64); err == nil {
			return n
		}
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		if f < 0 || math.IsNaN(f) {
			return 0
		}
		return uint64(f)
	}
	return 0
}

// convBytesToUint64 按小端序把字节切片解读为 uint64，最多使用前 8 个字节。
func convBytesToUint64(data []byte) uint64 {
	var buf [8]byte
	copy(buf[:], data)
	return binary.LittleEndian.Uint64(buf[:])
}

// convTimeFromUnix 按数值大小把时间戳转换为 time.Time，自动识别秒、毫秒与纳秒。
func convTimeFromUnix(n int64) time.Time {
	switch {
	case n == 0:
		return time.Time{}
	case n > -1e12 && n < 1e12:
		return time.Unix(n, 0)
	case n > -1e15 && n < 1e15:
		return time.Unix(n/1e3, (n%1e3)*int64(time.Millisecond))
	default:
		return time.Unix(0, n)
	}
}

// convStringToTime 依次尝试内置布局解析字符串，纯数字按时间戳处理。
func convStringToTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range convTimeLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t
		}
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return convTimeFromUnix(n)
	}
	return time.Time{}
}

// convSliceValues 展开切片/数组为 []any，其他类型返回 false。
func convSliceValues(v any) ([]any, bool) {
	v = convIndirect(v)
	if convIsNil(v) {
		return nil, false
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	result := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		result[i] = rv.Index(i).Interface()
	}
	return result, true
}

// convJSONSliceValues 尝试把 JSON 数组字符串/[]byte 解析为 []any。
func convJSONSliceValues(v any) ([]any, bool) {
	data, ok := convJSONBytes(v)
	if !ok {
		return nil, false
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, false
	}
	var result []any
	if err := convDecodeJSON(data, &result); err != nil {
		return nil, false
	}
	return result, true
}

// convJSONBytes 提取 JSON 字符串/[]byte 的字节内容。
func convJSONBytes(v any) ([]byte, bool) {
	switch val := v.(type) {
	case string:
		return []byte(val), true
	case []byte:
		return val, true
	}
	return nil, false
}

// convDecodeJSON 使用 json.Number 解码 JSON，避免大整数丢失精度。
func convDecodeJSON(data []byte, dst any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return decoder.Decode(dst)
}

// convToSliceAny 把任意值展开为 []any，支持 JSON 数组字符串。
func convToSliceAny(v any) ([]any, bool) {
	if items, ok := convJSONSliceValues(v); ok {
		return items, true
	}
	return convSliceValues(v)
}

// convSliceOf 将任意值按元素转换为 []T。
func convSliceOf[T any](v any, fn func(any) T) []T {
	if convIsNil(v) {
		return nil
	}
	if items, ok := convJSONSliceValues(v); ok {
		v = items
	}
	if values, ok := convSliceValues(v); ok {
		result := make([]T, len(values))
		for i, item := range values {
			result[i] = fn(item)
		}
		return result
	}
	// 空字符串按空切片处理。
	if s, ok := v.(string); ok && s == "" {
		return []T{}
	}
	return []T{fn(v)}
}

// convToMap 把 map、结构体或 JSON 对象转换为 map[string]any。
func convToMap(v any, deep bool) map[string]any {
	m := convSourceMap(v)
	if m == nil {
		return nil
	}
	if !deep {
		return m
	}
	result := make(map[string]any, len(m))
	for k, val := range m {
		result[k] = convDeepValue(val)
	}
	return result
}

// convSourceMap 把 map、结构体或 JSON 对象转换为键为字符串的 map（浅拷贝）。
func convSourceMap(src any) map[string]any {
	if rv, ok := src.(reflect.Value); ok {
		if rv.IsValid() && rv.CanInterface() {
			src = rv.Interface()
		}
	}
	src = convIndirect(src)
	if src == nil {
		return nil
	}
	if m, ok := src.(map[string]any); ok {
		result := make(map[string]any, len(m))
		for k, val := range m {
			result[k] = val
		}
		return result
	}
	rv := reflect.ValueOf(src)
	switch rv.Kind() {
	case reflect.Map:
		result := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			result[ConvString(iter.Key().Interface())] = iter.Value().Interface()
		}
		return result
	case reflect.Struct:
		if rv.Type() == reflect.TypeOf(time.Time{}) {
			return nil
		}
		result := make(map[string]any)
		for _, field := range convStructFields(rv.Type(), nil) {
			fv, ok := convFieldByIndex(rv, field.index, false)
			if !ok || !fv.CanInterface() {
				continue
			}
			result[field.names[0]] = fv.Interface()
		}
		return result
	case reflect.String, reflect.Slice:
		data, ok := convJSONBytes(src)
		if !ok {
			return nil
		}
		trimmed := bytes.TrimSpace(data)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			return nil
		}
		var result map[string]any
		if err := convDecodeJSON(data, &result); err != nil {
			return nil
		}
		return result
	default:
		return nil
	}
}

// convDeepValue 递归展开结构体、map 与切片，返回可直接序列化的值。
// 指针、通道、函数等类型保持原值，与 gconv 的 MapDeep 行为一致。
func convDeepValue(v any) any {
	if src, ok := v.(reflect.Value); ok {
		if !src.IsValid() || !src.CanInterface() {
			return nil
		}
		v = src.Interface()
	}
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	// 指针、通道、函数、接口保持原值，与 gconv 的 MapDeep 行为一致。
	kind := rv.Kind()
	if kind == reflect.Pointer || kind == reflect.Chan || kind == reflect.Func || kind == reflect.Interface {
		return v
	}
	if convIsNil(v) {
		return nil
	}
	switch rv.Kind() {
	case reflect.Map:
		return convToMap(v, true)
	case reflect.Struct:
		if rv.Type() == reflect.TypeOf(time.Time{}) {
			return v
		}
		return convToMap(v, true)
	case reflect.Slice, reflect.Array:
		if rv.Type().Elem().Kind() == reflect.Uint8 {
			return v
		}
		result := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result[i] = convDeepValue(rv.Index(i).Interface())
		}
		return result
	default:
		return v
	}
}

// convStructField 描述结构体中参与转换的字段及其访问路径。
type convStructField struct {
	// names 是匹配用的名称列表：gconv 标签、json 标签、字段名，首个元素用于输出。
	names []string
	index []int
}

// convStructFields 返回结构体中参与转换的字段列表，匿名内嵌结构体会被展开。
func convStructFields(t reflect.Type, prefix []int) []convStructField {
	fields := make([]convStructField, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		index := append(append([]int(nil), prefix...), i)
		if f.Anonymous {
			ft := f.Type
			if ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if ft.Kind() == reflect.Struct && ft != reflect.TypeOf(time.Time{}) {
				fields = append(fields, convStructFields(ft, index)...)
				continue
			}
		}
		if f.PkgPath != "" {
			continue
		}
		names, skip := convFieldNames(f)
		if skip {
			continue
		}
		fields = append(fields, convStructField{names: names, index: index})
	}
	return fields
}

// convFieldNames 按 gconv 标签、json 标签、字段名的顺序返回字段的候选匹配名。
func convFieldNames(f reflect.StructField) (names []string, skip bool) {
	names = make([]string, 0, 3)
	for _, tag := range []string{"gconv", "json"} {
		tagValue, ok := f.Tag.Lookup(tag)
		if !ok {
			continue
		}
		parts := strings.Split(tagValue, ",")
		if parts[0] == "-" {
			return nil, true
		}
		if parts[0] != "" {
			names = append(names, parts[0])
		}
	}
	names = append(names, f.Name)
	return names, false
}

// convFieldByIndex 按索引路径取得字段值；alloc 为 true 时会为 nil 的指针字段分配内存。
func convFieldByIndex(rv reflect.Value, index []int, alloc bool) (reflect.Value, bool) {
	for _, i := range index {
		for rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				if !alloc || !rv.CanSet() {
					return reflect.Value{}, false
				}
				rv.Set(reflect.New(rv.Type().Elem()))
			}
			rv = rv.Elem()
		}
		if rv.Kind() != reflect.Struct {
			return reflect.Value{}, false
		}
		rv = rv.Field(i)
	}
	return rv, true
}

// convApplyMapToStruct 把 map 中的键值按字段名匹配写入结构体。
func convApplyMapToStruct(m map[string]any, dst reflect.Value) {
	lookup := make(map[string]any, len(m))
	for k, val := range m {
		lookup[strings.ToLower(k)] = val
	}
	for _, field := range convStructFields(dst.Type(), nil) {
		var raw any
		found := false
		for _, name := range field.names {
			if val, ok := lookup[strings.ToLower(name)]; ok {
				raw, found = val, true
				break
			}
		}
		if !found {
			continue
		}
		fv, ok := convFieldByIndex(dst, field.index, true)
		if !ok || !fv.CanSet() {
			continue
		}
		_ = convAssign(raw, fv)
	}
}

// convAssign 把 src 赋值给可写的 dst，结构体按字段增量覆盖。
func convAssign(src any, dst reflect.Value) error {
	if !dst.IsValid() || !dst.CanSet() {
		return fmt.Errorf("utils: 目标不可赋值，类型为 %s", dst.Type())
	}
	if dst.Kind() == reflect.Pointer {
		if convIsNil(src) {
			dst.SetZero()
			return nil
		}
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return convAssign(src, dst.Elem())
	}
	if dst.Kind() == reflect.Struct && dst.Type() != reflect.TypeOf(time.Time{}) {
		m := convSourceMap(src)
		if m == nil {
			return nil
		}
		convApplyMapToStruct(m, dst)
		return nil
	}
	dst.Set(convToType(src, dst.Type()))
	return nil
}

// convToType 将任意值转换为目标类型，返回该类型的值。
func convToType(src any, dstType reflect.Type) reflect.Value {
	if rv, ok := src.(reflect.Value); ok {
		if rv.IsValid() && rv.CanInterface() {
			src = rv.Interface()
		}
	}
	if dstType.Kind() == reflect.Pointer {
		ptr := reflect.New(dstType.Elem())
		if !convIsNil(src) {
			ptr.Elem().Set(convToType(src, dstType.Elem()))
		}
		return ptr
	}
	out := reflect.New(dstType).Elem()
	if convIsNil(src) {
		return out
	}
	sv := reflect.ValueOf(src)
	if sv.Type() == dstType {
		return sv
	}
	if sv.Type().AssignableTo(dstType) {
		return sv
	}
	switch dstType.Kind() {
	case reflect.Interface:
		if sv.Type().Implements(dstType) {
			return sv
		}
		return out
	case reflect.String:
		out.SetString(ConvString(src))
		return out
	case reflect.Bool:
		out.SetBool(ConvBool(src))
		return out
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		out.SetInt(ConvInt64(src))
		return out
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		out.SetUint(ConvUint64(src))
		return out
	case reflect.Float32, reflect.Float64:
		out.SetFloat(ConvFloat64(src))
		return out
	case reflect.Slice:
		if dstType.Elem().Kind() == reflect.Uint8 {
			if data := ConvBytes(src); data != nil && reflect.TypeOf(data).ConvertibleTo(dstType) {
				out.Set(reflect.ValueOf(data).Convert(dstType))
			}
			return out
		}
		items, ok := convToSliceAny(src)
		if !ok {
			return out
		}
		out.Set(reflect.MakeSlice(dstType, len(items), len(items)))
		for i, item := range items {
			out.Index(i).Set(convToType(item, dstType.Elem()))
		}
		return out
	case reflect.Array:
		items, ok := convToSliceAny(src)
		if !ok {
			return out
		}
		for i := 0; i < out.Len() && i < len(items); i++ {
			out.Index(i).Set(convToType(items[i], dstType.Elem()))
		}
		return out
	case reflect.Map:
		return convMapToType(src, dstType)
	case reflect.Struct:
		if dstType == reflect.TypeOf(time.Time{}) {
			out.Set(reflect.ValueOf(ConvTime(src)))
			return out
		}
		m := convSourceMap(src)
		if m == nil {
			return out
		}
		convApplyMapToStruct(m, out)
		return out
	default:
		return out
	}
}

// convMapToType 把任意值转换为指定类型的 map。
func convMapToType(src any, dstType reflect.Type) reflect.Value {
	out := reflect.New(dstType).Elem()
	out.Set(reflect.MakeMap(dstType))
	m := convSourceMap(src)
	if m == nil {
		return out
	}
	keyType := dstType.Key()
	valueType := dstType.Elem()
	for k, val := range m {
		out.SetMapIndex(convToType(k, keyType), convToType(val, valueType))
	}
	return out
}
