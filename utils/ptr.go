package utils

// Ptr 泛型指针构造，适用于任意类型
func Ptr[T any](v T) *T {
	return &v
}

// StrPtr 字符串转指针
func StrPtr(s string) *string {
	return &s
}

// IntPtr int转指针
func IntPtr(i int) *int {
	return &i
}

// Int8Ptr int8转指针
func Int8Ptr(i int8) *int8 {
	return &i
}

// Int16Ptr int16转指针
func Int16Ptr(i int16) *int16 {
	return &i
}

// Int32Ptr int32转指针
func Int32Ptr(i int32) *int32 {
	return &i
}

// Int64Ptr int64转指针
func Int64Ptr(i int64) *int64 {
	return &i
}

// UIntPtr uint转指针
func UIntPtr(u uint) *uint {
	return &u
}

// UInt8Ptr uint8（byte）转指针
func UInt8Ptr(u uint8) *uint8 {
	return &u
}

// UInt16Ptr uint16转指针
func UInt16Ptr(u uint16) *uint16 {
	return &u
}

// UInt32Ptr uint32转指针
func UInt32Ptr(u uint32) *uint32 {
	return &u
}

// UInt64Ptr uint64转指针
func UInt64Ptr(u uint64) *uint64 {
	return &u
}

// Float32Ptr float32转指针
func Float32Ptr(f float32) *float32 {
	return &f
}

// Float64Ptr float64转指针
func Float64Ptr(f float64) *float64 {
	return &f
}

// BoolPtr bool转指针
func BoolPtr(b bool) *bool {
	return &b
}

// ByteSlicePtr 字节切片转指针
func ByteSlicePtr(b []byte) *[]byte {
	return &b
}

// Deref 解引用指针，nil 时返回类型零值
func Deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

// DerefOr 解引用指针，nil 时返回指定默认值
func DerefOr[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

// Coalesce 返回第一个非 nil 指针，全部为 nil 时返回 nil
func Coalesce[T any](ptrs ...*T) *T {
	for _, p := range ptrs {
		if p != nil {
			return p
		}
	}
	return nil
}

// Nonzero 指针非 nil 且指向非零值时返回 true
func Nonzero[T comparable](p *T) bool {
	var zero T
	return p != nil && *p != zero
}

// Equal 比较两个指针指向的值是否相等（nil 视为相等）
func Equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// MapValues 将 map[K]*V 转换为 map[K]V，nil 指针按零值处理
func MapValues[K comparable, V any](m map[K]*V) map[K]V {
	result := make(map[K]V, len(m))
	for k, v := range m {
		result[k] = Deref(v)
	}
	return result
}
