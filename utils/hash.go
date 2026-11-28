package utils

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"os"
)

// 本文件提供哈希摘要相关的工具函数，全部基于 Go 标准库实现，不依赖第三方库。
//
// 内容涵盖与 GoFrame 加密组件对应的能力：
//   - ghash：通用哈希计算；
//   - gmd5：MD5 摘要；
//   - gsha1：SHA1 摘要；
//   - gsha256：SHA256 摘要；
//   - gcrc32：CRC32 校验和。
//
// 为便于分组与避免与业务代码重名，所有导出函数统一使用 Hash 前缀；
// 摘要结果均为小写十六进制字符串。

// ---------- 字符串摘要 ----------

// HashMD5 计算字符串的 MD5 摘要，返回 32 位小写十六进制字符串。
//
// 注意：MD5 已不适合用于安全场景（如密码存储），仅建议用于校验和、
// 缓存键等非安全用途；密码请使用 HashPassword。
//
// 示例：
//
//	sum := utils.HashMD5("hello") // 返回 "5d41402abc4b2a76b9719d911017c592"
func HashMD5(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// HashSHA1 计算字符串的 SHA1 摘要，返回 40 位小写十六进制字符串。
//
// 注意：SHA1 已不适合用于安全场景，仅建议用于校验和等非安全用途。
//
// 示例：
//
//	sum := utils.HashSHA1("hello") // 返回 "aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d"
func HashSHA1(s string) string {
	sum := sha1.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// HashSHA256 计算字符串的 SHA256 摘要，返回 64 位小写十六进制字符串。
//
// 示例：
//
//	sum := utils.HashSHA256("hello") // 返回 "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
func HashSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// HashCRC32 计算字符串的 CRC32 校验和，使用 IEEE 多项式。
//
// CRC32 不是加密算法，仅用于检测数据是否损坏，不能用于防篡改。
//
// 示例：
//
//	sum := utils.HashCRC32("hello") // 返回 907060871
func HashCRC32(s string) uint32 {
	return crc32.ChecksumIEEE([]byte(s))
}

// ---------- 文件摘要 ----------

// HashFileMD5 读取指定文件并计算其 MD5 摘要，返回 32 位小写十六进制字符串。
//
// 文件不存在、无权限或读取失败时返回带有中文提示的错误。
//
// 示例：
//
//	sum, err := utils.HashFileMD5("/path/to/file.txt")
//	if err != nil {
//		fmt.Println(err)
//	}
func HashFileMD5(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件 %q 失败：%w", path, err)
	}
	return HashBytesMD5(data), nil
}

// HashFileSHA256 读取指定文件并计算其 SHA256 摘要，返回 64 位小写十六进制字符串。
//
// 文件不存在、无权限或读取失败时返回带有中文提示的错误。
//
// 示例：
//
//	sum, err := utils.HashFileSHA256("/path/to/file.txt")
//	if err != nil {
//		fmt.Println(err)
//	}
func HashFileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读取文件 %q 失败：%w", path, err)
	}
	return HashBytesSHA256(data), nil
}

// ---------- 字节切片摘要 ----------

// HashBytesMD5 计算字节切片的 MD5 摘要，返回 32 位小写十六进制字符串。
//
// 与 HashMD5 的差别仅在于输入是原始字节，适合处理文件内容或二进制数据。
//
// 示例：
//
//	sum := utils.HashBytesMD5([]byte("hello")) // 与 utils.HashMD5("hello") 结果一致
func HashBytesMD5(b []byte) string {
	sum := md5.Sum(b)
	return hex.EncodeToString(sum[:])
}

// HashBytesSHA256 计算字节切片的 SHA256 摘要，返回 64 位小写十六进制字符串。
//
// 与 HashSHA256 的差别仅在于输入是原始字节，适合处理文件内容或二进制数据。
//
// 示例：
//
//	sum := utils.HashBytesSHA256([]byte("hello")) // 与 utils.HashSHA256("hello") 结果一致
func HashBytesSHA256(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
