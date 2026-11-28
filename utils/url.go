package utils

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// 本文件提供 URL 编码与查询参数处理工具函数，全部基于 Go 标准库的 net/url 实现，
// 不依赖第三方库，对应 GoFrame encoding/gurl 组件的核心能力：
//   - 单个值的编码与解码（url.QueryEscape / url.QueryUnescape）；
//   - 键值对的查询字符串编码与解析（map[string]string 与查询字符串互转）。
//
// 编码遵循 application/x-www-form-urlencoded 规则：空格编码为 "+"，
// 非保留字符以外的字节统一编码为 %XX（UTF-8 字节逐个编码），因此中文可以正常往返。

// ---------- 单值编解码 ----------

// URLEncode 对字符串做 URL 查询参数编码（url.QueryEscape）。
//
// 空格会被编码为 "+"，中文按 UTF-8 字节编码为 %XX 形式。
//
// 示例：
//
//	s := utils.URLEncode("a b&c") // 返回 "a+b%26c"
func URLEncode(s string) string {
	return url.QueryEscape(s)
}

// URLDecode 对 URL 查询参数编码的字符串做解码（url.QueryUnescape）。
//
// 输入包含非法的 %XX 转义序列时返回错误，错误信息为中文。
//
// 示例：
//
//	s, err := utils.URLDecode("a+b%26c") // s 为 "a b&c"
func URLDecode(s string) (string, error) {
	decoded, err := url.QueryUnescape(s)
	if err != nil {
		return "", fmt.Errorf("解码 URL 参数失败：%w", err)
	}
	return decoded, nil
}

// ---------- 查询字符串编解码 ----------

// URLValuesEncode 将键值对编码为查询字符串，按键名升序排列，便于稳定输出与测试。
//
// 键与值都会做 URL 编码；传入空 map 时返回空字符串。
//
// 示例：
//
//	query := utils.URLValuesEncode(map[string]string{"b": "2", "a": "1"}) // 返回 "a=1&b=2"
func URLValuesEncode(values map[string]string) string {
	if len(values) == 0 {
		return ""
	}
	// 先对键排序，保证同样的数据每次得到完全一致的字符串。
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, url.QueryEscape(key)+"="+url.QueryEscape(values[key]))
	}
	return strings.Join(pairs, "&")
}

// URLValuesDecode 将查询字符串解析为键值对。
//
// 同名 key 出现多次时只保留第一个值；键或值包含非法转义序列时返回错误，错误信息为中文。
// 查询字符串中的 "+" 会被还原为空格，与 URLValuesEncode 的行为对应。
//
// 示例：
//
//	values, err := utils.URLValuesDecode("a=1&b=2") // values 为 map[a:1 b:2]
func URLValuesDecode(query string) (map[string]string, error) {
	parsed, err := url.ParseQuery(query)
	if err != nil {
		return nil, fmt.Errorf("解析 URL 查询字符串失败：%w", err)
	}
	result := make(map[string]string, len(parsed))
	for key := range parsed {
		// parsed.Get 取同名 key 的第一个值。
		result[key] = parsed.Get(key)
	}
	return result, nil
}
