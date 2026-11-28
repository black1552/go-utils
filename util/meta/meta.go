// Package meta 提供结构体标签（struct tag）元数据的读取工具。
//
// 标签以 reflect.StructTag 的字符串形式传入，例如：
//
//	`json:"name,omitempty" gorm:"column:id"`
//
// 解析统一基于 reflect.StructTag.Lookup，由标准库处理引号、转义与键边界，
// 因此 `json:"xml"` 这类值中出现其他键名的写法不会被误判为存在该键。
package meta

import (
	"reflect"
	"strings"
)

// Get 返回标签 tag 中键 key 对应的完整值，不存在时返回空字符串。
//
// 返回值是引号内的原始内容，逗号参数会一并保留，例如 `json:"name,omitempty"`
// 返回 "name,omitempty"。键存在但值为空（`json:""`）时返回空字符串；
// 标签格式非法（缺少冒号、引号未闭合、冒号后不是引号等）时按不存在处理。
//
// 示例：
//
//	meta.Get(`json:"name,omitempty"`, "json")            // "name,omitempty"
//	meta.Get(`json:"name" gorm:"column:id"`, "gorm")     // "column:id"
//	meta.Get(`json:"name"`, "xml")                       // ""
//	meta.Get(`json:"xml"`, "xml")                        // ""
func Get(tag, key string) string {
	value, _ := reflect.StructTag(tag).Lookup(key)
	return value
}

// GetName 返回标签 tag 中键 key 对应值的第一个逗号分段，不存在时返回空字符串。
//
// 逗号之后的参数（如 omitempty）会被丢弃；值以逗号开头时（`json:",omitempty"`）
// 第一段为空，同样返回空字符串。
//
// 示例：
//
//	meta.GetName(`json:"name,omitempty"`, "json") // "name"
//	meta.GetName(`json:"name"`, "json")           // "name"
//	meta.GetName(`json:",omitempty"`, "json")     // ""
//	meta.GetName(`json:"name"`, "xml")            // ""
func GetName(tag, key string) string {
	name, _, _ := strings.Cut(Get(tag, key), ",")
	return name
}

// Has 判断标签 tag 中是否存在键 key。
//
// 只按键名精确匹配：`jsonx:"a"` 不算存在键 json；键存在但值为空（`json:""`）时返回 true。
//
// 示例：
//
//	meta.Has(`json:"name"`, "json")        // true
//	meta.Has(`json:""`, "json")            // true
//	meta.Has(`json:"name"`, "xml")         // false
//	meta.Has(`jsonx:"name"`, "json")       // false
func Has(tag, key string) bool {
	_, ok := reflect.StructTag(tag).Lookup(key)
	return ok
}

// Priority 按 keys 的顺序查找，返回第一个存在的键的 GetName 结果。
//
// 全部键都不存在或 keys 为空时返回空字符串。命中的键即使 GetName 为空也立即返回，
// 不再继续尝试后面的键。
//
// 示例：
//
//	tag := `json:"name,omitempty" gorm:"column:id"`
//	meta.Priority(tag, "json", "gorm") // "name"
//	meta.Priority(tag, "yaml", "gorm") // "column"
//	meta.Priority(tag, "yaml", "toml") // ""
func Priority(tag string, keys ...string) string {
	for _, key := range keys {
		if Has(tag, key) {
			return GetName(tag, key)
		}
	}
	return ""
}
