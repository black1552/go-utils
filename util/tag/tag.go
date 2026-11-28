// Package tag 提供按结构体标签读取字段值的工具函数。
package tag

import (
	"reflect"
	"strings"
)

// fieldInfo 描述一个可读取的导出字段。
type fieldInfo struct {
	name  string
	value reflect.Value
	tag   reflect.StructTag
}

// exportedFields 返回 object 中的导出字段信息，顺序与字段声明顺序一致。
//
// object 可以是结构体，也可以是指向结构体的指针（支持多级指针）。
// object 为 nil、指针为 nil 或最终类型不是结构体时返回 nil。
//
// 未导出字段与匿名字段（嵌入字段）会被跳过，匿名字段的内容不会展开。
func exportedFields(object any) []fieldInfo {
	rv := reflect.ValueOf(object)
	for rv.IsValid() && rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return nil
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() || rv.Kind() != reflect.Struct {
		return nil
	}
	t := rv.Type()
	fields := make([]fieldInfo, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		// 只保留导出字段；匿名字段整体跳过，不展开其内部字段。
		if sf.PkgPath != "" || sf.Anonymous {
			continue
		}
		fv := rv.Field(i)
		if !fv.CanInterface() {
			continue
		}
		fields = append(fields, fieldInfo{name: sf.Name, value: fv, tag: sf.Tag})
	}
	return fields
}

// tagValue 返回字段在 tagName 标签上的原始取值（去除首尾空白）。
//
// 第二个返回值表示字段是否带有该标签。
func (f fieldInfo) tagValue(tagName string) (string, bool) {
	raw, ok := f.tag.Lookup(tagName)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(raw), true
}

// nameInTag 返回字段在 tagName 标签中逗号前的名称。
//
// 字段没有该标签，或标签名称为空（如 `json:",omitempty"`）时，返回字段名。
func (f fieldInfo) nameInTag(tagName string) string {
	raw, ok := f.tagValue(tagName)
	if !ok {
		return f.name
	}
	name := strings.TrimSpace(strings.Split(raw, ",")[0])
	if name == "" {
		return f.name
	}
	return name
}

// Get 按标签读取结构体的导出字段，返回“标签名 → 字段值”的映射。
//
// 规则如下：
//   - 只处理导出字段；未导出字段与匿名字段（嵌入字段）一律跳过，嵌入字段的内容不会展开；
//   - 字段带有 tagName 标签时，键取标签值中逗号前的名称；
//     没有该标签或标签名称为空时，键取字段名；
//   - 标签名称为 "-" 的字段会被跳过，例如 `json:"-"`；
//   - 多个字段的标签名相同时，按字段声明顺序保留第一个；
//   - object 可以是指向结构体的指针；nil、nil 指针以及非结构体输入返回空映射；
//   - 返回值始终是非 nil 的映射。
//
// 示例：
//
//	type User struct {
//		Name string `json:"name"`
//		Age  int    `json:"age,omitempty"`
//	}
//	tag.Get(User{Name: "张三", Age: 18}, "json")
//	// map[string]any{"name": "张三", "age": 18}
func Get(object any, tagName string) map[string]any {
	fields := exportedFields(object)
	result := make(map[string]any, len(fields))
	for _, field := range fields {
		key := field.nameInTag(tagName)
		if key == "-" {
			continue
		}
		if _, exists := result[key]; exists {
			continue
		}
		result[key] = field.value.Interface()
	}
	return result
}

// GetByName 按标签名称查找字段并返回其值。
//
// 匹配规则与 Get 一致：使用 tagName 标签值中逗号前的名称做精确匹配；
// 字段没有该标签或标签名称为空时，用字段名参与匹配；
// 标签名称为 "-" 的字段、未导出字段与匿名字段不参与匹配。
// 多个字段匹配时，返回声明顺序中的第一个。
//
// 未找到时返回 nil 和 false。object 可以是指向结构体的指针；
// nil、nil 指针以及非结构体输入一律返回 nil 和 false。
//
// 示例：
//
//	type User struct {
//		Name string `json:"name"`
//		Age  int    `json:"age,omitempty"`
//	}
//	tag.GetByName(User{Name: "张三", Age: 18}, "json", "name") // "张三", true
//	tag.GetByName(User{Name: "张三", Age: 18}, "json", "id")   // nil, false
func GetByName(object any, tagName, name string) (any, bool) {
	for _, field := range exportedFields(object) {
		fieldName := field.nameInTag(tagName)
		if fieldName == "-" || fieldName != name {
			continue
		}
		return field.value.Interface(), true
	}
	return nil, false
}

// Fields 返回结构体导出字段在 tagName 标签上的原始取值列表。
//
// 返回值按字段声明顺序排列，保留逗号及其后的选项，
// 例如 `json:"age,omitempty"` 返回 "age,omitempty"；取值首尾空白会被去除。
// 没有该标签、标签值为空、标签名称为 "-" 的字段，以及未导出字段与匿名字段都会被跳过。
// object 可以是指向结构体的指针；nil、nil 指针以及非结构体输入返回空切片。
// 返回值始终是非 nil 的切片。
//
// 示例：
//
//	type User struct {
//		Name string `json:"name"`
//		Age  int    `json:"age,omitempty"`
//	}
//	tag.Fields(User{Name: "张三", Age: 18}, "json") // []string{"name", "age,omitempty"}
func Fields(object any, tagName string) []string {
	fields := exportedFields(object)
	result := make([]string, 0, len(fields))
	for _, field := range fields {
		raw, ok := field.tagValue(tagName)
		if !ok || raw == "" {
			continue
		}
		if strings.TrimSpace(strings.Split(raw, ",")[0]) == "-" {
			continue
		}
		result = append(result, raw)
	}
	return result
}
