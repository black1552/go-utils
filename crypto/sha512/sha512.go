// Package sha512 提供基于标准库的 SHA-512 摘要工具。
//
// 支持字符串、字节切片和文件内容的 SHA-512 摘要，结果统一为 128 个
// 小写十六进制字符（512 位），全部实现仅依赖 Go 标准库。
package sha512

import (
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"os"
)

// HashSHA512 计算字符串的 SHA-512 摘要，返回 128 个字符的小写十六进制字符串（512 位）。
//
// 示例：
//
//	sum := sha512.HashSHA512("hello")
func HashSHA512(s string) string {
	return HashBytesSHA512([]byte(s))
}

// HashBytesSHA512 计算字节切片的 SHA-512 摘要，返回 128 个字符的小写十六进制字符串（512 位）。
//
// 与 HashSHA512 的差别仅在于输入为原始字节，适合处理文件内容或二进制数据。
//
// 示例：
//
//	sum := sha512.HashBytesSHA512([]byte("hello"))
func HashBytesSHA512(b []byte) string {
	sum := sha512.Sum512(b)
	return hex.EncodeToString(sum[:])
}

// HashFileSHA512 读取指定文件并计算其 SHA-512 摘要，返回 128 个字符的小写十六进制字符串（512 位）。
//
// 文件不存在、无权限或读取失败时返回带有中文提示的错误。
//
// 示例：
//
//	sum, err := sha512.HashFileSHA512("/path/to/file.txt")
func HashFileSHA512(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件 %q 失败：%w", path, err)
	}
	return HashBytesSHA512(data), nil
}
