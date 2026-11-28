package utils

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// 本文件提供字符串相关的工具函数，全部基于 Go 标准库实现，不依赖第三方库。
//
// 内容涵盖与 GoFrame text/gstr 组件对应的核心能力：
//   - 查找与判断：包含、前后缀、子串计数；
//   - 拆分与拼接：Split、SplitAndTrim、SplitLines、Join；
//   - 替换与裁剪：Replace、ReplaceI、Trim 系列；
//   - 大小写与截取：大小写转换、SubStr、Len、Reverse；
//   - 命名转换：CamelCase、SnakeCase。
//
// 为便于分组与避免与业务代码重名，所有导出函数统一使用 Str 前缀。

// ---------- 查找与判断 ----------

// StrContains 判断字符串 s 中是否包含子串 substr。
//
// 示例：
//
//	ok := utils.StrContains("hello", "ell") // true
func StrContains(s, substr string) bool {
	return strings.Contains(s, substr)
}

// StrContainsAny 判断字符串 s 中是否包含 chars 中的任意一个字符。
//
// 示例：
//
//	ok := utils.StrContainsAny("hello", "lo") // true
func StrContainsAny(s, chars string) bool {
	return strings.ContainsAny(s, chars)
}

// StrContainsI 判断字符串 s 中是否包含子串 substr，忽略大小写。
//
// 示例：
//
//	ok := utils.StrContainsI("Hello", "hello") // true
func StrContainsI(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// StrHasPrefix 判断字符串 s 是否以 prefix 开头，prefix 为空时返回 true。
//
// 示例：
//
//	ok := utils.StrHasPrefix("hello", "he") // true
func StrHasPrefix(s, prefix string) bool {
	return strings.HasPrefix(s, prefix)
}

// StrHasSuffix 判断字符串 s 是否以 suffix 结尾，suffix 为空时返回 true。
//
// 示例：
//
//	ok := utils.StrHasSuffix("hello", "lo") // true
func StrHasSuffix(s, suffix string) bool {
	return strings.HasSuffix(s, suffix)
}

// StrCount 统计子串 substr 在字符串 s 中出现的非重叠次数，substr 为空时返回 0。
//
// 示例：
//
//	n := utils.StrCount("cheese", "e") // 3
func StrCount(s, substr string) int {
	if substr == "" {
		return 0
	}
	return strings.Count(s, substr)
}

// ---------- 拆分与拼接 ----------

// StrSplit 使用 sep 拆分字符串 s，sep 为空时按 rune 拆分，s 为空串时返回空切片。
//
// 示例：
//
//	parts := utils.StrSplit("a,b,c", ",") // ["a", "b", "c"]
func StrSplit(s, sep string) []string {
	if s == "" {
		return []string{}
	}
	if sep == "" {
		runes := []rune(s)
		parts := make([]string, 0, len(runes))
		for _, r := range runes {
			parts = append(parts, string(r))
		}
		return parts
	}
	return strings.Split(s, sep)
}

// StrSplitAndTrim 使用 sep 拆分字符串 s，对每项去除首尾空白并丢弃空项。
//
// 示例：
//
//	parts := utils.StrSplitAndTrim(" a , b ", ",") // ["a", "b"]
func StrSplitAndTrim(s, sep string) []string {
	parts := StrSplit(s, sep)
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

// StrSplitLines 按换行符拆分字符串 s，去掉每行行尾的 \r 并忽略末尾空行。
//
// 示例：
//
//	lines := utils.StrSplitLines("a\r\nb\r\n") // ["a", "b"]
func StrSplitLines(s string) []string {
	if s == "" {
		return []string{}
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSuffix(line, "\r")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// StrJoin 使用 sep 连接字符串切片 items，items 为空时返回空字符串。
//
// 示例：
//
//	s := utils.StrJoin([]string{"a", "b"}, "-") // "a-b"
func StrJoin(items []string, sep string) string {
	return strings.Join(items, sep)
}

// ---------- 替换 ----------

// StrReplace 把字符串 s 中的所有 old 替换为 new，等价于 strings.ReplaceAll。
//
// 示例：
//
//	s := utils.StrReplace("a-b-a", "a", "x") // "x-b-x"
func StrReplace(s, old, new string) string {
	return strings.ReplaceAll(s, old, new)
}

// StrReplaceI 把字符串 s 中的所有 old 替换为 new，忽略大小写，old 为空时原样返回 s。
//
// 示例：
//
//	s := utils.StrReplaceI("Hello HELLO", "hello", "hi") // "hi hi"
func StrReplaceI(s, old, new string) string {
	if old == "" {
		return s
	}
	// 引用元字符后构造大小写不敏感的正则，替换内容按字面量处理。
	pattern := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(old))
	return pattern.ReplaceAllLiteralString(s, new)
}

// ---------- 裁剪 ----------

// StrTrim 去除字符串 s 首尾的空白字符。
//
// 示例：
//
//	s := utils.StrTrim("  hello  ") // "hello"
func StrTrim(s string) string {
	return strings.TrimSpace(s)
}

// StrTrimLeft 去除字符串 s 开头连续出现的 cutset 中的字符。
//
// 示例：
//
//	s := utils.StrTrimLeft("xxhello", "x") // "hello"
func StrTrimLeft(s, cutset string) string {
	return strings.TrimLeft(s, cutset)
}

// StrTrimRight 去除字符串 s 结尾连续出现的 cutset 中的字符。
//
// 示例：
//
//	s := utils.StrTrimRight("helloxx", "x") // "hello"
func StrTrimRight(s, cutset string) string {
	return strings.TrimRight(s, cutset)
}

// StrTrimAll 去除字符串 s 中所有 unicode 空白字符。
//
// 示例：
//
//	s := utils.StrTrimAll(" a b\tc\n") // "abc"
func StrTrimAll(s string) string {
	var builder strings.Builder
	builder.Grow(len(s))
	for _, r := range s {
		if !unicode.IsSpace(r) {
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

// ---------- 大小写与截取 ----------

// StrToUpper 把字符串 s 转换为大写。
//
// 示例：
//
//	s := utils.StrToUpper("hello") // "HELLO"
func StrToUpper(s string) string {
	return strings.ToUpper(s)
}

// StrToLower 把字符串 s 转换为小写。
//
// 示例：
//
//	s := utils.StrToLower("HELLO") // "hello"
func StrToLower(s string) string {
	return strings.ToLower(s)
}

// StrUcFirst 把字符串 s 的首字母转换为大写，按 rune 处理。
//
// 示例：
//
//	s := utils.StrUcFirst("hello") // "Hello"
func StrUcFirst(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// StrLcFirst 把字符串 s 的首字母转换为小写，按 rune 处理。
//
// 示例：
//
//	s := utils.StrLcFirst("Hello") // "hello"
func StrLcFirst(s string) string {
	if s == "" {
		return ""
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// StrLen 返回字符串 s 的 rune 数量。
//
// 示例：
//
//	n := utils.StrLen("你好") // 2
func StrLen(s string) int {
	return utf8.RuneCountInString(s)
}

// StrSubStr 按 rune 下标截取子串，start 小于 0 视作 0，length 小于等于 0 返回空串，越界时自动截断。
//
// 示例：
//
//	s := utils.StrSubStr("hello", 1, 3) // "ell"
func StrSubStr(s string, start, length int) string {
	if length <= 0 {
		return ""
	}
	runes := []rune(s)
	if start < 0 {
		start = 0
	}
	if start >= len(runes) {
		return ""
	}
	if length > len(runes)-start {
		length = len(runes) - start
	}
	return string(runes[start : start+length])
}

// StrReverse 按 rune 反转字符串 s。
//
// 示例：
//
//	s := utils.StrReverse("你好") // "好你"
func StrReverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// StrRepeat 把字符串 s 重复 n 次，n 小于等于 0 时返回空串。
//
// 示例：
//
//	s := utils.StrRepeat("ab", 3) // "ababab"
func StrRepeat(s string, n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(s, n)
}

// StrIsNumeric 判断字符串 s 能否被 strconv.ParseFloat 成功解析。
//
// 示例：
//
//	ok := utils.StrIsNumeric("3.14") // true
func StrIsNumeric(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// ---------- 命名转换 ----------

// StrCamelCase 按下划线、连字符和空格切分字符串 s 并转换为大驼峰命名。
//
// 示例：
//
//	s := utils.StrCamelCase("user_name-test") // "UserNameTest"
func StrCamelCase(s string) string {
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return r == '_' || r == '-' || r == ' '
	})
	var builder strings.Builder
	builder.Grow(len(s))
	for _, part := range parts {
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		builder.WriteString(string(runes))
	}
	return builder.String()
}

// StrSnakeCase 把字符串 s 转换为蛇形命名，大写字母前插入下划线并转小写，连续大写按单词边界处理，已有下划线保留。
//
// 示例：
//
//	s := utils.StrSnakeCase("HTTPServer") // "http_server"
func StrSnakeCase(s string) string {
	runes := []rune(s)
	var builder strings.Builder
	builder.Grow(len(s) + len(runes)/2)
	for i, r := range runes {
		switch {
		case r == '_':
			builder.WriteRune('_')
		case r == '-' || r == ' ':
			builder.WriteRune('_')
		case unicode.IsUpper(r):
			if i > 0 {
				prev := runes[i-1]
				switch {
				case unicode.IsLower(prev) || unicode.IsDigit(prev):
					builder.WriteRune('_')
				case unicode.IsUpper(prev) && i+1 < len(runes) && unicode.IsLower(runes[i+1]):
					builder.WriteRune('_')
				}
			}
			builder.WriteRune(unicode.ToLower(r))
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
