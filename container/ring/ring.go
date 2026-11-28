// Package ring 提供并发安全的泛型固定容量环形缓冲区。
package ring

import "sync"

// Ring 是并发安全的固定容量环形缓冲区；写满后覆盖最旧元素。
//
// 示例：
//
//	r := ring.New[int](8)
//	r.Push(1)
type Ring[T any] struct {
	mu   sync.Mutex
	data []T
	head int
	size int
}

// New 创建并返回一个容量为 size 的环形缓冲区。
// size 小于或等于 0 时按 1 处理。
//
// 示例：
//
//	r := ring.New[int](8)
func New[T any](size int) *Ring[T] {
	if size <= 0 {
		size = 1
	}
	return &Ring[T]{data: make([]T, size)}
}

// Push 将元素 v 写入环形缓冲区。
// 缓冲区已满时覆盖最旧的元素。
//
// 示例：
//
//	r.Push(1)
func (r *Ring[T]) Push(v T) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(r.data) == 0 {
		r.data = make([]T, 1)
	}

	if r.size < len(r.data) {
		r.data[(r.head+r.size)%len(r.data)] = v
		r.size++
		return
	}

	r.data[r.head] = v
	r.head = (r.head + 1) % len(r.data)
}

// Pop 移除并返回最旧的元素。
// 环形缓冲区为空时返回零值和 false。
//
// 示例：
//
//	v, ok := r.Pop()
func (r *Ring[T]) Pop() (T, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.size == 0 {
		var zero T
		return zero, false
	}

	v := r.data[r.head]
	var zero T
	r.data[r.head] = zero
	r.head = (r.head + 1) % len(r.data)
	r.size--

	if r.size == 0 {
		r.head = 0
	}
	return v, true
}

// Len 返回环形缓冲区中当前元素的数量。
//
// 示例：
//
//	n := r.Len()
func (r *Ring[T]) Len() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.size
}

// Cap 返回环形缓冲区的容量。
//
// 示例：
//
//	n := r.Cap()
func (r *Ring[T]) Cap() int {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.data)
}

// IsFull 报告环形缓冲区是否已满。
//
// 示例：
//
//	full := r.IsFull()
func (r *Ring[T]) IsFull() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	return len(r.data) > 0 && r.size == len(r.data)
}

// Clear 移除环形缓冲区中的全部元素，并保留其容量。
//
// 示例：
//
//	r.Clear()
func (r *Ring[T]) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	clear(r.data)
	r.head = 0
	r.size = 0
}

// Slice 按从旧到新的顺序返回环形缓冲区中元素的副本。
//
// 示例：
//
//	items := r.Slice()
func (r *Ring[T]) Slice() []T {
	r.mu.Lock()
	defer r.mu.Unlock()

	items := make([]T, r.size)
	for i := 0; i < r.size; i++ {
		items[i] = r.data[(r.head+i)%len(r.data)]
	}
	return items
}
