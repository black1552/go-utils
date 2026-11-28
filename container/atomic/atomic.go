// Package atomic 提供轻量、并发安全的通用值类型。
package atomic

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Value 是使用读写锁保护的泛型值容器。
// 零值 Value 可以直接使用，其初始值为 T 的零值。
// Value 在首次使用后不应被复制。
//
// 示例：
//
//	v := atomic.NewValue(1)
//	v.Set(2)
//	fmt.Println(v.Get()) // 2
type Value[T any] struct {
	mu    sync.RWMutex
	value T
}

// NewValue 创建并返回一个 Value。
// value 为可选参数，用于设置初始值；省略时使用 T 的零值。
//
// 示例：
//
//	v := atomic.NewValue("hello")
func NewValue[T any](value ...T) *Value[T] {
	v := &Value[T]{}
	if len(value) > 0 {
		v.value = value[0]
	}
	return v
}

// Set 设置值。
//
// 示例：
//
//	v.Set(42)
func (v *Value[T]) Set(value T) {
	v.mu.Lock()
	defer v.mu.Unlock()

	v.value = value
}

// Get 返回当前值。
//
// 示例：
//
//	got := v.Get()
func (v *Value[T]) Get() T {
	v.mu.RLock()
	defer v.mu.RUnlock()

	return v.value
}

// Swap 设置新值并返回旧值。
// 读取旧值与写入新值在同一把锁内完成，因此返回的旧值一定是交换前的值。
//
// 示例：
//
//	old := v.Swap(2)
func (v *Value[T]) Swap(value T) T {
	v.mu.Lock()
	defer v.mu.Unlock()

	old := v.value
	v.value = value
	return old
}

// String 返回当前值的字符串表示，等价于 fmt.Sprint(v.Get())。
//
// 示例：
//
//	s := v.String()
func (v *Value[T]) String() string {
	return fmt.Sprint(v.Get())
}

// Int 是并发安全的整数类型，底层使用 atomic.Int64。
// 零值 Int 可以直接使用，其值为 0。
// Int 在首次使用后不应被复制。
//
// 示例：
//
//	var n atomic.Int
//	n.Add(1)
type Int struct {
	value atomic.Int64
}

// NewInt 创建并返回一个 Int。
// value 为可选参数，用于设置初始值；省略时初始值为 0。
//
// 示例：
//
//	n := atomic.NewInt(10)
func NewInt(value ...int) *Int {
	i := &Int{}
	if len(value) > 0 {
		i.value.Store(int64(value[0]))
	}
	return i
}

// Set 设置整数值。
//
// 示例：
//
//	n.Set(10)
func (i *Int) Set(value int) {
	i.value.Store(int64(value))
}

// Get 返回当前整数值。
//
// 示例：
//
//	got := n.Get()
func (i *Int) Get() int {
	return int(i.value.Load())
}

// Add 将 delta 原子地加到当前值上，并返回相加后的结果。
//
// 示例：
//
//	got := n.Add(1)
func (i *Int) Add(delta int) int {
	return int(i.value.Add(int64(delta)))
}

// String 返回当前整数值的字符串表示。
//
// 示例：
//
//	s := n.String()
func (i *Int) String() string {
	return fmt.Sprint(i.Get())
}

// Bool 是并发安全的布尔类型，底层使用 atomic.Bool。
// 零值 Bool 可以直接使用，其值为 false。
// Bool 在首次使用后不应被复制。
//
// 示例：
//
//	var b atomic.Bool
//	b.Set(true)
type Bool struct {
	value atomic.Bool
}

// NewBool 创建并返回一个 Bool。
// value 为可选参数，用于设置初始值；省略时初始值为 false。
//
// 示例：
//
//	b := atomic.NewBool(true)
func NewBool(value ...bool) *Bool {
	b := &Bool{}
	if len(value) > 0 {
		b.value.Store(value[0])
	}
	return b
}

// Set 设置布尔值。
//
// 示例：
//
//	b.Set(true)
func (b *Bool) Set(value bool) {
	b.value.Store(value)
}

// Get 返回当前布尔值。
//
// 示例：
//
//	got := b.Get()
func (b *Bool) Get() bool {
	return b.value.Load()
}

// Toggle 原子地翻转布尔值，并返回翻转后的值。
//
// 示例：
//
//	got := b.Toggle()
func (b *Bool) Toggle() bool {
	for {
		old := b.value.Load()
		if b.value.CompareAndSwap(old, !old) {
			return !old
		}
	}
}
