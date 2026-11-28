package utils

import (
	"math/rand/v2"
)

// 本文件提供随机数与随机字符串相关的工具函数，全部基于 Go 标准库 math/rand/v2 实现，
// 不依赖第三方库。
//
// 内容涵盖与 GoFrame grand 组件对应的能力：
//   - RandInt：闭区间随机整数；
//   - RandIntN：半开区间随机整数；
//   - RandString、RandStringUpper：随机字符串；
//   - RandBytes：随机字节切片；
//   - RandPerm：随机排列。
//
// 注意：math/rand/v2 的顶层函数并发安全，适合普通业务场景；
// 若用于令牌、密钥等安全敏感场景，请改用 crypto/rand（参见 Guid）。

// randCharset 是 RandString 使用的字符集：大小写字母与数字。
const randCharset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// randCharsetUpper 是 RandStringUpper 使用的字符集：大写字母与数字。
const randCharsetUpper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// RandInt 返回闭区间 [min, max] 内的随机整数。
//
// min 大于 max 时会自动交换两者，因此调用方无需关心参数顺序；min 等于 max 时直接返回该值。
//
// 示例：
//
//	n := utils.RandInt(1, 10) // 1 到 10（含）之间的随机整数
//	m := utils.RandInt(10, 1) // 参数顺序颠倒时同样返回 1 到 10 之间的随机整数
func RandInt(min, max int) int {
	if min > max {
		min, max = max, min
	}
	if min == max {
		return min
	}
	return min + rand.IntN(max-min+1)
}

// RandIntN 返回半开区间 [0, n) 内的随机整数。
//
// n 小于等于 0 时返回 0，避免上层调用因参数异常而 panic。
//
// 示例：
//
//	n := utils.RandIntN(10) // 0 到 9 之间的随机整数
func RandIntN(n int) int {
	if n <= 0 {
		return 0
	}
	return rand.IntN(n)
}

// RandString 返回长度为 n 的随机字符串，字符取自大小写字母与数字。
//
// n 小于等于 0 时返回空字符串。
//
// 示例：
//
//	s := utils.RandString(8) // 例如 "aB3dE7gH"
func RandString(n int) string {
	if n <= 0 {
		return ""
	}
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = randCharset[rand.IntN(len(randCharset))]
	}
	return string(buf)
}

// RandStringUpper 返回长度为 n 的随机字符串，字符取自大写字母与数字。
//
// n 小于等于 0 时返回空字符串。
//
// 示例：
//
//	s := utils.RandStringUpper(8) // 例如 "A3D7E9H2"
func RandStringUpper(n int) string {
	if n <= 0 {
		return ""
	}
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = randCharsetUpper[rand.IntN(len(randCharsetUpper))]
	}
	return string(buf)
}

// RandBytes 返回长度为 n 的随机字节切片。
//
// n 小于等于 0 时返回 nil。
//
// 示例：
//
//	b := utils.RandBytes(16) // 16 个随机字节，如用于填充盐值
func RandBytes(n int) []byte {
	if n <= 0 {
		return nil
	}
	buf := make([]byte, n)
	for i := range buf {
		buf[i] = byte(rand.IntN(256))
	}
	return buf
}

// RandPerm 返回 0 到 n-1 的随机排列（每个元素恰好出现一次）。
//
// n 小于等于 0 时返回空切片。
//
// 示例：
//
//	perm := utils.RandPerm(5) // 例如 []int{3, 0, 4, 1, 2}
func RandPerm(n int) []int {
	if n <= 0 {
		return []int{}
	}
	return rand.Perm(n)
}
