// Package sha256 提供基于标准库的 SHA-256 摘要工具。
//
// 支持任意值、字符串、字节切片与文件内容的 SHA-256 摘要，结果统一为
// 64 个小写十六进制字符（256 位），全部实现仅依赖 Go 标准库。
//
// 示例：
//
//	sum := sha256.Encrypt("hello") // 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
//	fileSum, err := sha256.EncryptFile("data.txt")
//	if err != nil {
//		log.Println(err)
//	}
package sha256

import (
	stdsha256 "crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

// Encrypt 计算任意值的 SHA-256 摘要，返回 64 个字符的小写十六进制字符串（256 位）。
//
// value 为 string 或 []byte 时直接使用原始内容，实现 fmt.Stringer 的值
// 使用 String() 的结果，其它类型按 fmt.Sprint 转换后计算。
//
// 示例：
//
//	sum := sha256.Encrypt("hello")
//	sum = sha256.Encrypt([]byte("hello"))
//	sum = sha256.Encrypt(12345) // 对任意值计算
func Encrypt(value any) string {
	return EncryptBytes(valueBytes(value))
}

// EncryptString 计算字符串的 SHA-256 摘要，返回 64 个字符的小写十六进制字符串（256 位）。
//
// 示例：
//
//	sum := sha256.EncryptString("hello")
func EncryptString(s string) string {
	return EncryptBytes([]byte(s))
}

// EncryptBytes 计算字节切片的 SHA-256 摘要，返回 64 个字符的小写十六进制字符串（256 位）。
//
// 适合处理文件内容或二进制数据。
//
// 示例：
//
//	sum := sha256.EncryptBytes([]byte("hello"))
func EncryptBytes(data []byte) string {
	digest := stdsha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

// EncryptFile 读取指定文件并计算其 SHA-256 摘要，返回 64 个字符的小写十六进制字符串（256 位）。
//
// 文件不存在、无权限或读取失败时返回带有中文提示的错误。
//
// 示例：
//
//	sum, err := sha256.EncryptFile("data.txt")
func EncryptFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("读取文件 %q 失败：%w", path, err)
	}
	defer file.Close()

	hasher := stdsha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("读取文件 %q 失败：%w", path, err)
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// valueBytes 把任意值转换为参与摘要计算的字节。
func valueBytes(value any) []byte {
	switch v := value.(type) {
	case nil:
		return nil
	case []byte:
		return v
	case string:
		return []byte(v)
	case fmt.Stringer:
		return []byte(v.String())
	default:
		return []byte(fmt.Sprint(v))
	}
}
