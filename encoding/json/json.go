// Package json 提供 JSON 解析与基于路径的取值/设置工具。
package json

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Json 封装解析后的 JSON 数据。
//
// 解析后的数据由 any 表示：对象为 map[string]any，数组为 []any，
// 数字为 json.Number，字符串、布尔值与 null 分别对应 string、bool 与 nil。
// 路径使用 "." 分隔，数组使用数字下标（如 users.0.name），空路径表示根节点。
// Json 不提供并发保护，多个协程同时读写同一实例时需自行加锁。
//
// 示例：
//
//	j, err := json.NewString(`{"name":"gopher"}`)
//	fmt.Println(j.GetString("name")) // gopher
type Json struct {
	// data 保存解析后的 JSON 根节点。
	data any
}

// New 解析 JSON 字节切片并返回 *Json。
//
// 内部使用 json.Decoder 并开启 UseNumber，数字会被解析为 json.Number，
// 从而在转换为整型时保留精度。data 不是合法 JSON（包括空内容）时返回错误。
//
// 示例：
//
//	j, err := json.New([]byte(`{"name":"gopher"}`))
//	if err != nil {
//		return
//	}
//	fmt.Println(j.GetString("name")) // gopher
func New(data []byte) (*Json, error) {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, fmt.Errorf("json: 解析 JSON 失败: %w", err)
	}
	return &Json{data: value}, nil
}

// NewString 解析 JSON 字符串并返回 *Json。
//
// 行为与 New 一致，s 不是合法 JSON 时返回错误。
//
// 示例：
//
//	j, err := json.NewString(`{"name":"gopher"}`)
//	if err != nil {
//		return
//	}
//	fmt.Println(j.GetString("name")) // gopher
func NewString(s string) (*Json, error) {
	return New([]byte(s))
}

// Get 返回 path 对应的值，路径不存在或类型不匹配时返回 nil。
//
// path 为空时返回根节点；对象按字符串键查找，数组按十进制数字下标查找。
//
// 示例：
//
//	j, _ := json.NewString(`{"users":[{"name":"alice"}]}`)
//	fmt.Println(j.Get("users.0.name")) // alice
func (j *Json) Get(path string) any {
	value, ok := j.get(path)
	if !ok {
		return nil
	}
	return value
}

// GetString 返回 path 对应值的字符串形式，路径不存在时返回空字符串。
//
// json.Number、浮点数与布尔值会被转换为对应文本，nil 返回空字符串。
//
// 示例：
//
//	j, _ := json.NewString(`{"name":"gopher","age":12}`)
//	fmt.Println(j.GetString("name")) // gopher
//	fmt.Println(j.GetString("age"))  // 12
func (j *Json) GetString(path string) string {
	value, ok := j.get(path)
	if !ok || value == nil {
		return ""
	}
	return valueString(value)
}

// GetInt 返回 path 对应值的 int 形式，路径不存在或无法转换时返回 0。
//
// 支持 json.Number、浮点数、整型、布尔值以及可解析的数字字符串。
//
// 示例：
//
//	j, _ := json.NewString(`{"age":12,"price":12.5}`)
//	fmt.Println(j.GetInt("age"))   // 12
//	fmt.Println(j.GetInt("price")) // 12
func (j *Json) GetInt(path string) int {
	value, ok := j.get(path)
	if !ok {
		return 0
	}
	result, ok := valueInt64(value)
	if !ok {
		return 0
	}
	return int(result)
}

// GetInt64 返回 path 对应值的 int64 形式，路径不存在或无法转换时返回 0。
//
// 转换规则与 GetInt 一致，适合处理超过 int 范围的整数。
//
// 示例：
//
//	j, _ := json.NewString(`{"big":9007199254740993}`)
//	fmt.Println(j.GetInt64("big")) // 9007199254740993
func (j *Json) GetInt64(path string) int64 {
	value, ok := j.get(path)
	if !ok {
		return 0
	}
	result, ok := valueInt64(value)
	if !ok {
		return 0
	}
	return result
}

// GetFloat64 返回 path 对应值的 float64 形式，路径不存在或无法转换时返回 0。
//
// 支持 json.Number、数值类型、布尔值以及可解析的数字字符串。
//
// 示例：
//
//	j, _ := json.NewString(`{"price":12.5}`)
//	fmt.Println(j.GetFloat64("price")) // 12.5
func (j *Json) GetFloat64(path string) float64 {
	value, ok := j.get(path)
	if !ok {
		return 0
	}
	result, ok := valueFloat64(value)
	if !ok {
		return 0
	}
	return result
}

// GetBool 返回 path 对应值的 bool 形式，路径不存在或无法转换时返回 false。
//
// 布尔值原样返回，数字按是否为 0 转换，字符串按 strconv.ParseBool 转换。
//
// 示例：
//
//	j, _ := json.NewString(`{"active":true}`)
//	fmt.Println(j.GetBool("active")) // true
func (j *Json) GetBool(path string) bool {
	value, ok := j.get(path)
	if !ok {
		return false
	}
	result, ok := valueBool(value)
	if !ok {
		return false
	}
	return result
}

// GetStringSlice 返回 path 对应数组的 []string 形式。
//
// 数组中的每个元素都会转换为字符串；路径不存在、值不是数组时返回 nil。
//
// 示例：
//
//	j, _ := json.NewString(`{"tags":["go","json"]}`)
//	fmt.Println(j.GetStringSlice("tags")) // [go json]
func (j *Json) GetStringSlice(path string) []string {
	value, ok := j.get(path)
	if !ok || value == nil {
		return nil
	}
	return valueStringSlice(value)
}

// Exists 判断 path 是否存在。
//
// 路径指向的值为 null 时同样返回 true；空路径在根节点已解析时返回 true。
//
// 示例：
//
//	j, _ := json.NewString(`{"a":{"b":1}}`)
//	fmt.Println(j.Exists("a.b")) // true
//	fmt.Println(j.Exists("a.c")) // false
func (j *Json) Exists(path string) bool {
	_, ok := j.get(path)
	return ok
}

// Set 将 value 写入 path 对应位置，写入成功返回 nil。
//
// 仅支持对象路径：路径不存在时会自动创建中间对象；数组下标不支持写入，
// 遇到数组节点或根节点不是对象时返回错误。path 为空时返回错误。
//
// 示例：
//
//	j, _ := json.NewString(`{"a":{"b":1}}`)
//	_ = j.Set("a.c", 2)   // 新建 a.c
//	_ = j.Set("x.y", "z") // 自动创建中间对象 x
func (j *Json) Set(path string, value any) error {
	if j == nil {
		return fmt.Errorf("json: 不能对 nil *Json 调用 Set")
	}
	segments := splitPath(path)
	if len(segments) == 0 {
		return fmt.Errorf("json: 路径 %q 为空，无法设置", path)
	}
	if j.data == nil {
		j.data = make(map[string]any)
	}
	root, ok := j.data.(map[string]any)
	if !ok {
		return fmt.Errorf("json: 根节点不是对象，无法设置路径 %q", path)
	}
	current := root
	for i, segment := range segments[:len(segments)-1] {
		next, exists := current[segment]
		if !exists || next == nil {
			child := make(map[string]any)
			current[segment] = child
			current = child
			continue
		}
		child, ok := next.(map[string]any)
		if !ok {
			return fmt.Errorf("json: 路径 %q 中的 %q 不是对象，无法写入", path, strings.Join(segments[:i+1], "."))
		}
		current = child
	}
	current[segments[len(segments)-1]] = value
	return nil
}

// Remove 删除 path 对应的对象键或数组元素。
//
// 删除成功返回 true，路径不存在、路径为空或路径无法解析时返回 false。
// 删除数组元素后其后的元素会前移。
//
// 示例：
//
//	j, _ := json.NewString(`{"a":{"b":1,"c":2}}`)
//	fmt.Println(j.Remove("a.b")) // true
//	fmt.Println(j.Remove("a.b")) // false
func (j *Json) Remove(path string) bool {
	if j == nil {
		return false
	}
	segments := splitPath(path)
	if len(segments) == 0 {
		return false
	}
	updated, removed := removeAt(j.data, segments)
	if removed {
		j.data = updated
	}
	return removed
}

// ToBytes 将根节点编码为 JSON 字节切片。
//
// 编码结果中的 map 键按字典序排序，json.Number 按原始文本输出。
//
// 示例：
//
//	j, _ := json.NewString(`{"a":1}`)
//	b, err := j.ToBytes()
//	fmt.Println(string(b), err) // {"a":1} <nil>
func (j *Json) ToBytes() ([]byte, error) {
	if j == nil {
		return nil, fmt.Errorf("json: 不能对 nil *Json 调用 ToBytes")
	}
	data, err := json.Marshal(j.data)
	if err != nil {
		return nil, fmt.Errorf("json: 编码 JSON 失败: %w", err)
	}
	return data, nil
}

// ToString 将根节点编码为 JSON 字符串。
//
// 编码失败时返回空字符串。
//
// 示例：
//
//	j, _ := json.NewString(`{"a":1}`)
//	fmt.Println(j.ToString()) // {"a":1}
func (j *Json) ToString() string {
	data, err := j.ToBytes()
	if err != nil {
		return ""
	}
	return string(data)
}

// get 沿 path 查找值，第二个返回值表示路径是否存在。
func (j *Json) get(path string) (any, bool) {
	if j == nil {
		return nil, false
	}
	segments := splitPath(path)
	if len(segments) == 0 {
		return j.data, true
	}
	current := j.data
	for _, segment := range segments {
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[segment]
			if !ok {
				return nil, false
			}
			current = value
		case []any:
			index, ok := parseIndex(segment, len(node))
			if !ok {
				return nil, false
			}
			current = node[index]
		default:
			return nil, false
		}
	}
	return current, true
}

// removeAt 删除 node 中相对路径 segments 指向的节点，返回更新后的节点与是否删除。
func removeAt(node any, segments []string) (any, bool) {
	if len(segments) == 0 {
		return node, false
	}
	segment := segments[0]
	switch current := node.(type) {
	case map[string]any:
		value, ok := current[segment]
		if !ok {
			return node, false
		}
		if len(segments) == 1 {
			delete(current, segment)
			return current, true
		}
		updated, removed := removeAt(value, segments[1:])
		if !removed {
			return node, false
		}
		current[segment] = updated
		return current, true
	case []any:
		index, ok := parseIndex(segment, len(current))
		if !ok {
			return node, false
		}
		if len(segments) == 1 {
			return append(current[:index], current[index+1:]...), true
		}
		updated, removed := removeAt(current[index], segments[1:])
		if !removed {
			return node, false
		}
		current[index] = updated
		return current, true
	default:
		return node, false
	}
}

// splitPath 将路径拆分为非空片段，空路径或全为空白的路径返回 nil。
func splitPath(path string) []string {
	if path == "" {
		return nil
	}
	parts := strings.Split(path, ".")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segments = append(segments, part)
	}
	return segments
}

// parseIndex 将数组下标片段解析为有效下标。
func parseIndex(segment string, length int) (int, bool) {
	if segment == "" {
		return 0, false
	}
	for i := 0; i < len(segment); i++ {
		if segment[i] < '0' || segment[i] > '9' {
			return 0, false
		}
	}
	index, err := strconv.Atoi(segment)
	if err != nil || index < 0 || index >= length {
		return 0, false
	}
	return index, true
}

// valueString 将任意值转换为字符串。
func valueString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case int:
		return strconv.Itoa(v)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	default:
		return fmt.Sprint(value)
	}
}

// valueInt64 将任意值转换为 int64。
func valueInt64(value any) (int64, bool) {
	switch v := value.(type) {
	case json.Number:
		if result, err := v.Int64(); err == nil {
			return result, true
		}
		if result, err := v.Float64(); err == nil {
			return int64(result), true
		}
		return 0, false
	case float64:
		return int64(v), true
	case float32:
		return int64(v), true
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), true
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		return int64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case string:
		text := strings.TrimSpace(v)
		if result, err := strconv.ParseInt(text, 10, 64); err == nil {
			return result, true
		}
		if result, err := strconv.ParseFloat(text, 64); err == nil {
			return int64(result), true
		}
		return 0, false
	default:
		return 0, false
	}
}

// valueFloat64 将任意值转换为 float64。
func valueFloat64(value any) (float64, bool) {
	switch v := value.(type) {
	case json.Number:
		if result, err := v.Float64(); err == nil {
			return result, true
		}
		return 0, false
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int8:
		return float64(v), true
	case int16:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint:
		return float64(v), true
	case uint8:
		return float64(v), true
	case uint16:
		return float64(v), true
	case uint32:
		return float64(v), true
	case uint64:
		return float64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case string:
		if result, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return result, true
		}
		return 0, false
	default:
		return 0, false
	}
}

// valueBool 将任意值转换为 bool。
func valueBool(value any) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case json.Number:
		if result, err := v.Float64(); err == nil {
			return result != 0, true
		}
		return false, false
	case float64:
		return v != 0, true
	case float32:
		return v != 0, true
	case int:
		return v != 0, true
	case int8:
		return v != 0, true
	case int16:
		return v != 0, true
	case int32:
		return v != 0, true
	case int64:
		return v != 0, true
	case uint:
		return v != 0, true
	case uint8:
		return v != 0, true
	case uint16:
		return v != 0, true
	case uint32:
		return v != 0, true
	case uint64:
		return v != 0, true
	case string:
		result, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return false, false
		}
		return result, true
	default:
		return false, false
	}
}

// valueStringSlice 将数组值转换为 []string，非数组值返回 nil。
func valueStringSlice(value any) []string {
	switch v := value.(type) {
	case []string:
		result := make([]string, len(v))
		copy(result, v)
		return result
	case []any:
		result := make([]string, len(v))
		for i, item := range v {
			result[i] = valueString(item)
		}
		return result
	default:
		return nil
	}
}
