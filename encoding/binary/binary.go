// Package binary 提供基于 Go 标准库的小端序二进制编解码工具函数。
//
// 本包不依赖任何第三方库，仅使用 encoding/binary 与 math，能力与 GoFrame 的
// encoding/binary 组件保持一致：
//   - 整数：int64、uint64、int32 的编码与解码；
//   - 浮点数：float64、float32 的编码与解码。
//
// 所有多字节数值统一按小端序（Little Endian）排列，即低位字节在前，
// 这与 x86/ARM 等主流平台的本地字节序一致，跨端通信时无需额外转换。
//
// 解码函数对长度异常做了容错处理：字节数不足时高位补 0，字节数超出时只取
// 前面的字节，因此传入 nil、空切片或超长切片都不会 panic。
package binary

import (
	"encoding/binary"
	"math"
)

// 数值类型在内存中的固定字节宽度，解码时用于补齐短切片。
const (
	int64Size   = 8
	uint64Size  = 8
	int32Size   = 4
	float64Size = 8
	float32Size = 4
)

// EncodeInt64 将 int64 编码为 8 字节小端序字节切片。
//
// 负数按二进制补码表示，因此编解码结果可无损还原。
//
// 示例：
//
//	b := binary.EncodeInt64(int64(1)) // b 为 []byte{1, 0, 0, 0, 0, 0, 0, 0}
func EncodeInt64(v int64) []byte {
	b := make([]byte, int64Size)
	binary.LittleEndian.PutUint64(b, uint64(v))
	return b
}

// DecodeInt64 将字节切片按小端序解码为 int64。
//
// 字节数不足 8 时高位补 0，超出 8 时只取前 8 个字节；b 为 nil 或空切片时返回 0。
//
// 示例：
//
//	v := binary.DecodeInt64([]byte{1, 0, 0, 0, 0, 0, 0, 0}) // v 为 int64(1)
func DecodeInt64(b []byte) int64 {
	var buf [int64Size]byte
	copy(buf[:], b)
	return int64(binary.LittleEndian.Uint64(buf[:]))
}

// EncodeUint64 将 uint64 编码为 8 字节小端序字节切片。
//
// 示例：
//
//	b := binary.EncodeUint64(uint64(1)) // b 为 []byte{1, 0, 0, 0, 0, 0, 0, 0}
func EncodeUint64(v uint64) []byte {
	b := make([]byte, uint64Size)
	binary.LittleEndian.PutUint64(b, v)
	return b
}

// DecodeUint64 将字节切片按小端序解码为 uint64。
//
// 字节数不足 8 时高位补 0，超出 8 时只取前 8 个字节；b 为 nil 或空切片时返回 0。
//
// 示例：
//
//	v := binary.DecodeUint64([]byte{1, 0, 0, 0, 0, 0, 0, 0}) // v 为 uint64(1)
func DecodeUint64(b []byte) uint64 {
	var buf [uint64Size]byte
	copy(buf[:], b)
	return binary.LittleEndian.Uint64(buf[:])
}

// EncodeInt32 将 int32 编码为 4 字节小端序字节切片。
//
// 负数按二进制补码表示，因此编解码结果可无损还原。
//
// 示例：
//
//	b := binary.EncodeInt32(int32(1)) // b 为 []byte{1, 0, 0, 0}
func EncodeInt32(v int32) []byte {
	b := make([]byte, int32Size)
	binary.LittleEndian.PutUint32(b, uint32(v))
	return b
}

// DecodeInt32 将字节切片按小端序解码为 int32。
//
// 字节数不足 4 时高位补 0，超出 4 时只取前 4 个字节；b 为 nil 或空切片时返回 0。
//
// 示例：
//
//	v := binary.DecodeInt32([]byte{1, 0, 0, 0}) // v 为 int32(1)
func DecodeInt32(b []byte) int32 {
	var buf [int32Size]byte
	copy(buf[:], b)
	return int32(binary.LittleEndian.Uint32(buf[:]))
}

// EncodeFloat64 将 float64 编码为 IEEE 754 双精度、8 字节小端序字节切片。
//
// 示例：
//
//	b := binary.EncodeFloat64(1.5) // 长度为 8，可按小端序还原为 1.5
func EncodeFloat64(v float64) []byte {
	b := make([]byte, float64Size)
	binary.LittleEndian.PutUint64(b, math.Float64bits(v))
	return b
}

// DecodeFloat64 将字节切片按小端序解码为 float64。
//
// 字节数不足 8 时高位补 0，超出 8 时只取前 8 个字节；b 为 nil 或空切片时返回 0。
//
// 示例：
//
//	v := binary.DecodeFloat64(binary.EncodeFloat64(1.5)) // v 为 1.5
func DecodeFloat64(b []byte) float64 {
	var buf [float64Size]byte
	copy(buf[:], b)
	return math.Float64frombits(binary.LittleEndian.Uint64(buf[:]))
}

// EncodeFloat32 将 float32 编码为 IEEE 754 单精度、4 字节小端序字节切片。
//
// 示例：
//
//	b := binary.EncodeFloat32(1.5) // 长度为 4，可按小端序还原为 1.5
func EncodeFloat32(v float32) []byte {
	b := make([]byte, float32Size)
	binary.LittleEndian.PutUint32(b, math.Float32bits(v))
	return b
}

// DecodeFloat32 将字节切片按小端序解码为 float32。
//
// 字节数不足 4 时高位补 0，超出 4 时只取前 4 个字节；b 为 nil 或空切片时返回 0。
//
// 示例：
//
//	v := binary.DecodeFloat32(binary.EncodeFloat32(1.5)) // v 为 float32(1.5)
func DecodeFloat32(b []byte) float32 {
	var buf [float32Size]byte
	copy(buf[:], b)
	return math.Float32frombits(binary.LittleEndian.Uint32(buf[:]))
}
