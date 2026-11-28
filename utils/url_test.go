package utils

import (
	"maps"
	"strings"
	"testing"
)

func TestURLEncodeRoundtrip(t *testing.T) {
	// 固定向量：空格编码为 "+"，特殊字符按 %XX 编码。
	if got := URLEncode("a b&c"); got != "a+b%26c" {
		t.Errorf("URLEncode(\"a b&c\") = %q，期望 %q", got, "a+b%26c")
	}

	cases := []string{
		"hello world",
		"你好，世界",
		"a b&c=d?e/f",
		"100% 完成",
		"path/to/file name.txt",
		"特殊字符 ~!@#$%^&*()_+-=[]{}|;:'\",.<>?/\\",
		"",
	}
	for _, s := range cases {
		encoded := URLEncode(s)
		decoded, err := URLDecode(encoded)
		if err != nil {
			t.Fatalf("URLDecode(%q) 失败: %v", encoded, err)
		}
		if decoded != s {
			t.Errorf("URL 编码往返 = %q，期望 %q", decoded, s)
		}
	}
}

func TestURLDecodeInvalid(t *testing.T) {
	for _, s := range []string{"%zz", "abc%", "%"} {
		if _, err := URLDecode(s); err == nil {
			t.Errorf("URLDecode(%q) 应返回错误", s)
		} else if !strings.Contains(err.Error(), "解码 URL 参数失败") {
			t.Errorf("URLDecode(%q) 错误信息应为中文提示，实际为 %v", s, err)
		}
	}
}

func TestURLValuesEncodeSort(t *testing.T) {
	// 键名乱序传入，输出必须按 key 升序排列。
	query := URLValuesEncode(map[string]string{"b": "2", "a": "1"})
	if query != "a=1&b=2" {
		t.Fatalf("URLValuesEncode 排序结果 = %q，期望 %q", query, "a=1&b=2")
	}

	values, err := URLValuesDecode(query)
	if err != nil {
		t.Fatalf("URLValuesDecode 失败: %v", err)
	}
	if !maps.Equal(values, map[string]string{"a": "1", "b": "2"}) {
		t.Errorf("URLValuesDecode = %v，期望 map[a:1 b:2]", values)
	}

	if got := URLValuesEncode(nil); got != "" {
		t.Errorf("URLValuesEncode(nil) = %q，期望空字符串", got)
	}
	if got := URLValuesEncode(map[string]string{}); got != "" {
		t.Errorf("URLValuesEncode(空 map) = %q，期望空字符串", got)
	}
}

func TestURLValuesRoundtrip(t *testing.T) {
	cases := []map[string]string{
		{"name": "张三", "city": "北 京"},
		{"q": "a b&c=d", "page": "1", "size": "20"},
		{"empty": "", "key": "大小写 ABC"},
		{},
	}
	for _, original := range cases {
		query := URLValuesEncode(original)
		decoded, err := URLValuesDecode(query)
		if err != nil {
			t.Fatalf("URLValuesDecode(%q) 失败: %v", query, err)
		}
		if !maps.Equal(decoded, original) {
			t.Errorf("查询参数往返 = %v，期望 %v（编码串 %q）", decoded, original, query)
		}
	}

	// 空查询串解析为 nil map，长度应为 0 且不报错。
	if values, err := URLValuesDecode(""); err != nil || len(values) != 0 {
		t.Errorf("URLValuesDecode(\"\") = %v, err = %v，期望空 map 且无错误", values, err)
	}
}

func TestURLValuesDecodeFirstValue(t *testing.T) {
	values, err := URLValuesDecode("a=1&a=2&b=3")
	if err != nil {
		t.Fatalf("URLValuesDecode 失败: %v", err)
	}
	if values["a"] != "1" {
		t.Errorf("同名 key 应取第一个值，a = %q，期望 %q", values["a"], "1")
	}
	if values["b"] != "3" {
		t.Errorf("b = %q，期望 %q", values["b"], "3")
	}
}

func TestURLValuesDecodeInvalid(t *testing.T) {
	for _, query := range []string{"a=%zz", "%zz=1", "a=1&%"} {
		if _, err := URLValuesDecode(query); err == nil {
			t.Errorf("URLValuesDecode(%q) 应返回错误", query)
		} else if !strings.Contains(err.Error(), "解析 URL 查询字符串失败") {
			t.Errorf("URLValuesDecode(%q) 错误信息应为中文提示，实际为 %v", query, err)
		}
	}
}
