package utils

import (
	"bytes"
	"strings"
	"testing"
)

func TestBase64Roundtrip(t *testing.T) {
	cases := [][]byte{
		[]byte("hello"),
		[]byte("你好，世界"),
		[]byte("hello, 世界! 123 ~!@#$%^&*()"),
		{},
		nil,
	}
	for _, data := range cases {
		encoded := Base64Encode(data)
		decoded, err := Base64Decode(encoded)
		if err != nil {
			t.Fatalf("Base64Decode(%q) 失败: %v", encoded, err)
		}
		if !bytes.Equal(decoded, data) {
			t.Errorf("Base64 往返结果 = %q，期望 %q", decoded, data)
		}
	}

	// 固定向量，确认编码结果与标准 Base64 一致。
	if got := Base64Encode([]byte("hello")); got != "aGVsbG8=" {
		t.Errorf("Base64Encode(\"hello\") = %q，期望 %q", got, "aGVsbG8=")
	}
	if got, err := Base64DecodeString("5L2g5aW9"); err != nil || got != "你好" {
		t.Errorf("Base64DecodeString = %q, err = %v，期望 %q", got, err, "你好")
	}
}

func TestBase64String(t *testing.T) {
	cases := []string{
		"你好，世界",
		"hello world",
		"",
		"emoji 😀 与符号 &%",
	}
	for _, s := range cases {
		encoded := Base64EncodeString(s)
		decoded, err := Base64DecodeString(encoded)
		if err != nil {
			t.Fatalf("Base64DecodeString(%q) 失败: %v", encoded, err)
		}
		if decoded != s {
			t.Errorf("字符串 Base64 往返 = %q，期望 %q", decoded, s)
		}
	}
}

func TestBase64URL(t *testing.T) {
	// 覆盖 0x00-0xff 全部字节，标准 Base64 结果中必然出现 + 与 /。
	data := make([]byte, 256)
	for i := range data {
		data[i] = byte(i)
	}
	if !strings.ContainsAny(Base64Encode(data), "+/") {
		t.Fatal("测试数据未被标准 Base64 编码出 + 或 /，用例失去意义")
	}

	encoded := Base64URLEncode(data)
	if strings.ContainsAny(encoded, "+/=") {
		t.Errorf("Base64URLEncode 结果不应包含 + / =，实际为 %q", encoded)
	}
	decoded, err := Base64URLDecode(encoded)
	if err != nil {
		t.Fatalf("Base64URLDecode 失败: %v", err)
	}
	if !bytes.Equal(decoded, data) {
		t.Error("URL Safe Base64 往返结果不一致")
	}

	// 兼容带 "=" 填充的写法。
	padding := strings.Repeat("=", (4-len(encoded)%4)%4)
	if decoded, err := Base64URLDecode(encoded + padding); err != nil || !bytes.Equal(decoded, data) {
		t.Errorf("Base64URLDecode 处理填充失败: err = %v", err)
	}

	if got := Base64URLEncode([]byte("你好")); strings.ContainsAny(got, "+/=") {
		t.Errorf("中文 URL Safe 编码结果不合法: %q", got)
	}
}

func TestBase64DecodeInvalid(t *testing.T) {
	invalid := []string{
		"!!!not base64!!!",
		"aGVsbG8",   // 长度非法且缺少填充
		"aGVsbG8=x", // 填充位置错误
	}
	for _, s := range invalid {
		if _, err := Base64Decode(s); err == nil {
			t.Errorf("Base64Decode(%q) 应返回错误", s)
		} else if !strings.Contains(err.Error(), "解码") {
			t.Errorf("Base64Decode(%q) 错误信息应为中文提示，实际为 %v", s, err)
		}
	}

	// "//4=" 解码后为 0xff 0xfe，不是合法 UTF-8，转字符串应报错。
	if _, err := Base64DecodeString("//4="); err == nil {
		t.Error("Base64DecodeString 对非法 UTF-8 结果应返回错误")
	}

	if _, err := Base64URLDecode("%%%invalid%%%"); err == nil {
		t.Error("Base64URLDecode 对非法输入应返回错误")
	} else if !strings.Contains(err.Error(), "解码") {
		t.Errorf("Base64URLDecode 错误信息应为中文提示，实际为 %v", err)
	}
}
