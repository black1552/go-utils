// Package uid 提供 UUID 生成工具。
package uid

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// 本文件提供 UUID（GUID）生成相关的工具函数，全部基于 Go 标准库 crypto/rand 实现，
// 不依赖第三方库。
//
// 内容涵盖与 GoFrame guid 组件对应的能力：
//   - New：生成 RFC 4122 版本 4 的 UUID，小写带连字符；
//   - NewShort：生成 32 位小写十六进制字符串，无连字符。
//
// 随机源使用 crypto/rand，具备密码学强度，可直接用于请求 ID、追踪 ID、会话标识等场景。

// New 生成 RFC 4122 版本 4 的 UUID，返回小写、带连字符的 36 位字符串。
//
// 第 13 个十六进制字符固定为 4（版本位），第 17 个十六进制字符固定为 8、9、a、b 之一（变体位）。
// 随机源读取失败时返回空字符串。
//
// 示例：
//
//	id := uid.New() // 例如 "f47ac10b-58cc-4372-a567-0e02b2c3d479"
func New() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return ""
	}
	// 设置版本位为 4（第 7 字节高 4 位为 0100）。
	buf[6] = buf[6]&0x0f | 0x40
	// 设置变体位为 RFC 4122（第 9 字节高 2 位为 10）。
	buf[8] = buf[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}

// NewShort 生成 32 位小写十六进制字符串，即去掉连字符后的 UUID 形式。
//
// 随机源读取失败时返回空字符串。
//
// 示例：
//
//	id := uid.NewShort() // 例如 "f47ac10b58cc4372a5670e02b2c3d479"
func NewShort() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(buf[:])
}
