package utils

import (
	"encoding/base64"
	"fmt"
	"unicode/utf8"
)

// 本文件提供 Base64 编解码工具函数，全部基于 Go 标准库的 encoding/base64 实现，
// 不依赖第三方库。内容涵盖与 GoFrame encoding/gbase64 组件对应的能力：
//   - 标准 Base64：使用 A-Z、a-z、0-9、+、/ 字符集，按 4 字节分组带 "=" 填充；
//   - URL Safe Base64：使用 -、_ 替换 +、/ 字符，且不输出 "=" 填充，
//     可直接用于 URL 查询参数、文件名等场景。
//
// 标准编码与 URL Safe 编码的结果不能互相解码，选用时二者需保持一致。

// ---------- 标准 Base64 ----------

// Base64Encode 将字节切片编码为标准 Base64 字符串。
//
// 空切片与 nil 均编码为空字符串。编码结果包含 "=" 填充字符。
//
// 示例：
//
//	s := utils.Base64Encode([]byte("hello")) // 返回 "aGVsbG8="
func Base64Encode(data []byte) string {
	return base64.StdEncoding.EncodeToString(data)
}

// Base64Decode 将标准 Base64 字符串解码为字节切片。
//
// 输入包含非法字符、长度不合法或填充错误时返回错误，错误信息为中文。
//
// 示例：
//
//	data, err := utils.Base64Decode("aGVsbG8=") // data 为 []byte("hello")
func Base64Decode(s string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("解码 Base64 数据失败：%w", err)
	}
	return data, nil
}

// Base64EncodeString 将字符串按 UTF-8 编码后做标准 Base64 编码。
//
// 示例：
//
//	s := utils.Base64EncodeString("你好") // 中文按 UTF-8 字节编码
func Base64EncodeString(s string) string {
	return Base64Encode([]byte(s))
}

// Base64DecodeString 将标准 Base64 字符串解码为 UTF-8 字符串。
//
// 解码后的字节不是合法 UTF-8 时会返回错误，错误信息为中文。
//
// 示例：
//
//	s, err := utils.Base64DecodeString("5L2g5aW9") // s 为 "你好"
func Base64DecodeString(s string) (string, error) {
	data, err := Base64Decode(s)
	if err != nil {
		return "", err
	}
	// 解码结果必须是合法 UTF-8，否则转换为字符串会得到乱码。
	if !utf8.Valid(data) {
		return "", fmt.Errorf("解码 Base64 字符串失败：结果不是合法的 UTF-8 编码")
	}
	return string(data), nil
}

// ---------- URL Safe Base64 ----------

// Base64URLEncode 将字节切片编码为 URL Safe 的 Base64 字符串，且不带 "=" 填充。
//
// 编码结果只包含 A-Z、a-z、0-9、-、_ 字符，可安全放入 URL 路径或查询参数，
// 无需再做百分号编码。
//
// 示例：
//
//	s := utils.Base64URLEncode([]byte("你好")) // 结果中不含 + / = 字符
func Base64URLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

// Base64URLDecode 将 URL Safe 的 Base64 字符串解码为字节切片。
//
// 兼容带 "=" 填充与不带填充两种写法；输入包含非法字符时返回错误，错误信息为中文。
//
// 示例：
//
//	data, err := utils.Base64URLDecode("5L2g5aW9") // data 为 []byte("你好")
func Base64URLDecode(s string) ([]byte, error) {
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err == nil {
		return data, nil
	}
	// 部分调用方会保留 "=" 填充，这里再按带填充的 URL 编码尝试一次。
	if data, paddedErr := base64.URLEncoding.DecodeString(s); paddedErr == nil {
		return data, nil
	}
	return nil, fmt.Errorf("解码 URL Safe Base64 数据失败：%w", err)
}
