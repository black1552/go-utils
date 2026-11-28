package utils

// Ptr 泛型指针构造，适用于任意类型
//
// 示例：
//
//	p := utils.Ptr(42) // *int，值为 42
func Ptr[T any](v T) *T {
	return &v
}

// StrPtr 字符串转指针
//
// 示例：
//
//	s := utils.StrPtr("abc") // *string，值为 "abc"
func StrPtr(s string) *string {
	return &s
}

// IntPtr int转指针
//
// 示例：
//
//	i := utils.IntPtr(1) // *int，值为 1
func IntPtr(i int) *int {
	return &i
}

// Int8Ptr int8转指针
//
// 示例：
//
//	i := utils.Int8Ptr(int8(8)) // *int8，值为 8
func Int8Ptr(i int8) *int8 {
	return &i
}

// Int16Ptr int16转指针
//
// 示例：
//
//	i := utils.Int16Ptr(int16(16)) // *int16，值为 16
func Int16Ptr(i int16) *int16 {
	return &i
}

// Int32Ptr int32转指针
//
// 示例：
//
//	i := utils.Int32Ptr(int32(32)) // *int32，值为 32
func Int32Ptr(i int32) *int32 {
	return &i
}

// Int64Ptr int64转指针
//
// 示例：
//
//	i := utils.Int64Ptr(int64(64)) // *int64，值为 64
func Int64Ptr(i int64) *int64 {
	return &i
}

// UIntPtr uint转指针
//
// 示例：
//
//	u := utils.UIntPtr(uint(8)) // *uint，值为 8
func UIntPtr(u uint) *uint {
	return &u
}

// UInt8Ptr uint8（byte）转指针
//
// 示例：
//
//	b := utils.UInt8Ptr(byte(8)) // *uint8，值为 8
func UInt8Ptr(u uint8) *uint8 {
	return &u
}

// UInt16Ptr uint16转指针
//
// 示例：
//
//	u := utils.UInt16Ptr(uint16(16)) // *uint16，值为 16
func UInt16Ptr(u uint16) *uint16 {
	return &u
}

// UInt32Ptr uint32转指针
//
// 示例：
//
//	u := utils.UInt32Ptr(uint32(32)) // *uint32，值为 32
func UInt32Ptr(u uint32) *uint32 {
	return &u
}

// UInt64Ptr uint64转指针
//
// 示例：
//
//	u := utils.UInt64Ptr(uint64(64)) // *uint64，值为 64
func UInt64Ptr(u uint64) *uint64 {
	return &u
}

// Float32Ptr float32转指针
//
// 示例：
//
//	f := utils.Float32Ptr(float32(1.5)) // *float32，值为 1.5
func Float32Ptr(f float32) *float32 {
	return &f
}

// Float64Ptr float64转指针
//
// 示例：
//
//	f := utils.Float64Ptr(3.14) // *float64，值为 3.14
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr bool转指针
//
// 示例：
//
//	ok := utils.BoolPtr(true) // *bool，值为 true
func BoolPtr(b bool) *bool {
	return &b
}

// ByteSlicePtr 字节切片转指针
//
// 示例：
//
//	b := utils.ByteSlicePtr([]byte("abc")) // *[]byte，值为 []byte("abc")
func ByteSlicePtr(b []byte) *[]byte {
	return &b
}

// Deref 解引用指针，nil 时返回类型零值
//
// 示例：
//
//	v := utils.Deref(utils.IntPtr(1)) // 1，nil 指针返回 0
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// DerefOr 解引用指针，nil 时返回指定默认值
//
// 示例：
//
//	v := utils.DerefOr[int](nil, 10) // 10
func DerefOr[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

// Coalesce 返回第一个非 nil 指针，全部为 nil 时返回 nil
//
// 示例：
//
//	p := utils.Coalesce[int](nil, utils.IntPtr(2)) // *int，值为 2
func Coalesce[T any](ptrs ...*T) *T {
	for _, p := range ptrs {
		if p != nil {
			return p
		}
	}
	return nil
}

// Nonzero 指针非 nil 且指向非零值时返回 true
//
// 示例：
//
//	ok := utils.Nonzero(utils.IntPtr(1)) // true，指向 0 或 nil 时返回 false
func Nonzero[T comparable](p *T) bool {
	var zero T
	return p != nil && *p != zero
}

// Equal 比较两个指针指向的值是否相等（nil 视为相等）
//
// 示例：
//
//	ok := utils.Equal(utils.IntPtr(1), utils.IntPtr(1)) // true
func Equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// MapValues 将 map[K]*V 转换为 map[K]V，nil 指针按零值处理
//
// 示例：
//
//	m := utils.MapValues(map[string]*int{"a": utils.IntPtr(1)}) // map[string]int{"a": 1}
func MapValues[K comparable, V any](m map[K]*V) map[K]V {
	result := make(map[K]V, len(m))
	for k, v := range m {
		result[k] = Deref(v)
	}
	return result
}
