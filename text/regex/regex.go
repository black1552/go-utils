// Package regex 提供常用的正则表达式工具。
package regex

import (
	"fmt"
	"regexp"
)

// IsMatch 判断字符串 s 是否匹配正则表达式 pattern。
//
// 示例：
//
//	ok, err := regex.IsMatch(`^\d+$`, "123")
//	// ok == true，err == nil
func IsMatch(pattern, s string) (bool, error) {
	re, err := compile(pattern)
	if err != nil {
		return false, err
	}
	return re.MatchString(s), nil
}

// Match 返回字符串 s 中第一个匹配 pattern 的子串，无匹配时返回空字符串。
//
// 示例：
//
//	m, err := regex.Match(`\d+`, "订单 2024 号")
//	// m == "2024"，err == nil
func Match(pattern, s string) (string, error) {
	re, err := compile(pattern)
	if err != nil {
		return "", err
	}
	return re.FindString(s), nil
}

// MatchAll 返回字符串 s 中所有匹配 pattern 的子串，不包含子分组内容。
//
// 示例：
//
//	ms, err := regex.MatchAll(`\d+`, "a1b22c333")
//	// ms == []string{"1", "22", "333"}，err == nil
func MatchAll(pattern, s string) ([]string, error) {
	re, err := compile(pattern)
	if err != nil {
		return nil, err
	}
	return re.FindAllString(s, -1), nil
}

// MatchAllSub 返回字符串 s 中所有匹配 pattern 的结果及其子分组。
//
// 示例：
//
//	ms, err := regex.MatchAllSub(`(\w+)@(\w+)\.com`, "a@x.com b@y.com")
//	// ms == [][]string{{"a@x.com", "a", "x"}, {"b@y.com", "b", "y"}}，err == nil
func MatchAllSub(pattern, s string) ([][]string, error) {
	re, err := compile(pattern)
	if err != nil {
		return nil, err
	}
	return re.FindAllStringSubmatch(s, -1), nil
}

// Replace 将字符串 s 中所有匹配 pattern 的子串替换为 repl，repl 支持 $1 等分组引用。
//
// 示例：
//
//	out, err := regex.Replace(`\d+`, "a1b2", "#")
//	// out == "a#b#"，err == nil
func Replace(pattern, s, repl string) (string, error) {
	re, err := compile(pattern)
	if err != nil {
		return "", err
	}
	return re.ReplaceAllString(s, repl), nil
}

// ReplaceFunc 将字符串 s 中所有匹配 pattern 的子串交给 repl 处理后替换。
//
// 示例：
//
//	out, err := regex.ReplaceFunc(`[a-z]+`, "go 语言", strings.ToUpper)
//	// out == "GO 语言"，err == nil
func ReplaceFunc(pattern, s string, repl func(string) string) (string, error) {
	re, err := compile(pattern)
	if err != nil {
		return "", err
	}
	return re.ReplaceAllStringFunc(s, repl), nil
}

// Split 按正则表达式 pattern 分割字符串 s，返回分割后的子串切片。
//
// 示例：
//
//	parts, err := regex.Split(`[,;]`, "a,b;c")
//	// parts == []string{"a", "b", "c"}，err == nil
func Split(pattern, s string) ([]string, error) {
	re, err := compile(pattern)
	if err != nil {
		return nil, err
	}
	return re.Split(s, -1), nil
}

// Quote 转义字符串 s 中的正则元字符，使其可作为字面量参与匹配。
//
// 示例：
//
//	q := regex.Quote(`1+1=2`)
//	// q == `1\+1=2`
func Quote(s string) string {
	return regexp.QuoteMeta(s)
}

// Valid 判断正则表达式 pattern 是否合法。
//
// 示例：
//
//	ok := regex.Valid(`^\d+$`)
//	// ok == true
func Valid(pattern string) bool {
	_, err := regexp.Compile(pattern)
	return err == nil
}

// compile 编译正则表达式，失败时返回包含 pattern 的中文错误。
func compile(pattern string) (*regexp.Regexp, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("正则表达式 %q 无效：%w", pattern, err)
	}
	return re, nil
}
