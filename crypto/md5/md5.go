// Package md5 提供 MD5 摘要工具，支持任意值、字符串、字节切片与文件，
// 并支持链式调用输出全小写或全大写结果。
//
// 示例：
//
//	md5.New("hello").Lower() // 5d41402abc4b2a76b9719d911017c592
//	md5.New("hello").Upper() // 5D41402ABC4B2A76B9719D911017C592
//	md5.New(12345).Upper()   // 任意值
//	m := md5.New(nil).File("data.txt")
//	sum, err := m.Lower(), m.Err()
package md5

import (
	stdmd5 "crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"
)

// MD5 是链式 MD5 计算器，保存最近一次计算的摘要与错误。
//
// 请通过 New 创建；所有计算方法都返回自身，便于继续链式调用。
// Lower、Upper、Err 对 nil 接收者安全。
type MD5 struct {
	sum string
	err error
}

// New 计算任意值的 MD5 摘要，返回可继续链式调用的 MD5。
//
// value 为 string 或 []byte 时直接使用原始内容，实现 fmt.Stringer 的值
// 使用 String() 的结果，其它类型按 fmt.Sprint 转换后计算。
//
// 示例：
//
//	sum := md5.New("hello").Lower()
//	sum = md5.New([]byte("hello")).Upper()
//	sum = md5.New(12345).Lower() // 对任意值计算
func New(value any) *MD5 {
	m := &MD5{}
	m.sum = sum(valueBytes(value))
	return m
}

// String 使用新的字符串重新计算摘要，并返回自身以便链式调用。
//
// 示例：
//
//	sum := md5.New("a").String("hello").Lower()
func (m *MD5) String(s string) *MD5 {
	return m.Bytes([]byte(s))
}

// Bytes 使用新的字节切片重新计算摘要，并返回自身以便链式调用。
//
// 示例：
//
//	sum := md5.New(nil).Bytes([]byte("hello")).Upper()
func (m *MD5) Bytes(data []byte) *MD5 {
	if m == nil {
		return m
	}
	m.sum = sum(data)
	m.err = nil
	return m
}

// File 读取指定文件内容并计算摘要，返回自身以便链式调用。
//
// 文件读取失败时记录错误，Lower、Upper 返回空字符串，可通过 Err 获取原因。
//
// 示例：
//
//	m := md5.New(nil).File("data.txt")
//	sum := m.Lower()
//	if err := m.Err(); err != nil {
//		log.Println(err)
//	}
func (m *MD5) File(path string) *MD5 {
	if m == nil {
		return m
	}
	file, err := os.Open(path)
	if err != nil {
		m.sum = ""
		m.err = fmt.Errorf("读取文件 %q 失败：%w", path, err)
		return m
	}
	defer file.Close()

	hasher := stdmd5.New()
	if _, err := io.Copy(hasher, file); err != nil {
		m.sum = ""
		m.err = fmt.Errorf("读取文件 %q 失败：%w", path, err)
		return m
	}
	m.sum = hex.EncodeToString(hasher.Sum(nil))
	m.err = nil
	return m
}

// Lower 返回 32 个字符的全小写十六进制 MD5 值；计算失败或接收者为 nil 时返回空字符串。
//
// 示例：
//
//	sum := md5.New("hello").Lower() // 5d41402abc4b2a76b9719d911017c592
func (m *MD5) Lower() string {
	if m == nil || m.err != nil {
		return ""
	}
	return strings.ToLower(m.sum)
}

// Upper 返回 32 个字符的全大写十六进制 MD5 值；计算失败或接收者为 nil 时返回空字符串。
//
// 示例：
//
//	sum := md5.New("hello").Upper() // 5D41402ABC4B2A76B9719D911017C592
func (m *MD5) Upper() string {
	if m == nil || m.err != nil {
		return ""
	}
	return strings.ToUpper(m.sum)
}

// Err 返回链式计算过程中记录的错误；没有错误或接收者为 nil 时返回 nil。
//
// 示例：
//
//	if err := md5.New(nil).File("data.txt").Err(); err != nil {
//		log.Println(err)
//	}
func (m *MD5) Err() error {
	if m == nil {
		return nil
	}
	return m.err
}

// Encrypt 计算任意值的全小写 MD5 值，是 New(value).Lower() 的简写。
//
// 示例：
//
//	sum := md5.Encrypt("hello") // 5d41402abc4b2a76b9719d911017c592
//	sum = md5.Encrypt(12345)    // 对任意值计算
func Encrypt(value any) string {
	return New(value).Lower()
}

// EncryptFile 计算指定文件的全小写 MD5 值，是 New(nil).File(path).Lower() 的简写。
//
// 文件读取失败时返回错误。
//
// 示例：
//
//	sum, err := md5.EncryptFile("data.txt")
func EncryptFile(path string) (string, error) {
	m := &MD5{}
	m.File(path)
	return m.Lower(), m.Err()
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

// sum 计算字节切片的 MD5 十六进制字符串。
func sum(data []byte) string {
	digest := stdmd5.Sum(data)
	return hex.EncodeToString(digest[:])
}
