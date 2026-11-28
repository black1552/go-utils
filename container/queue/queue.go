// Package queue 提供并发安全的泛型 FIFO 队列。
package queue

import "sync"

// Queue 是并发安全的泛型 FIFO 队列。
// 零值 Queue 可以直接使用。
//
// 示例：
//
//	var q queue.Queue[int]
//	q.Push(1)
type Queue[T any] struct {
	mu   sync.Mutex
	data []T
	head int
}

// New 创建并返回一个空队列。
// capacity 为可选参数，仅用于预分配底层存储，不会限制队列长度。
//
// 示例：
//
//	q := queue.New[int](16)
func New[T any](capacity ...int) *Queue[T] {
	q := &Queue[T]{}
	if len(capacity) > 0 && capacity[0] > 0 {
		q.data = make([]T, 0, capacity[0])
	}
	return q
}

// Push 将元素 v 追加到队列尾部。
//
// 示例：
//
//	q.Push(1)
func (q *Queue[T]) Push(v T) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.head >= 64 && q.head*2 >= len(q.data) {
		q.compactLocked()
	}
	q.data = append(q.data, v)
}

// Pop 移除并返回队列头部元素。
// 队列为空时返回零值和 false。
//
// 示例：
//
//	v, ok := q.Pop()
func (q *Queue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.head >= len(q.data) {
		var zero T
		return zero, false
	}

	v := q.data[q.head]
	var zero T
	q.data[q.head] = zero
	q.head++

	if q.head == len(q.data) {
		q.data = q.data[:0]
		q.head = 0
	} else if q.head >= 64 && q.head*2 >= len(q.data) {
		q.compactLocked()
	}
	return v, true
}

// Peek 返回队列头部元素，但不移除它。
// 队列为空时返回零值和 false。
//
// 示例：
//
//	v, ok := q.Peek()
func (q *Queue[T]) Peek() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.head >= len(q.data) {
		var zero T
		return zero, false
	}
	return q.data[q.head], true
}

// Len 返回队列中当前元素的数量。
//
// 示例：
//
//	n := q.Len()
func (q *Queue[T]) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()

	return len(q.data) - q.head
}

// IsEmpty 报告队列是否为空。
//
// 示例：
//
//	empty := q.IsEmpty()
func (q *Queue[T]) IsEmpty() bool {
	q.mu.Lock()
	defer q.mu.Unlock()

	return q.head >= len(q.data)
}

// Clear 移除队列中的全部元素。
//
// 示例：
//
//	q.Clear()
func (q *Queue[T]) Clear() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.data = nil
	q.head = 0
}

// compactLocked 将有效元素前移并清除尾部引用。
// 调用方必须持有 q.mu。
func (q *Queue[T]) compactLocked() {
	if q.head == 0 {
		return
	}

	n := copy(q.data, q.data[q.head:])
	clear(q.data[n:])
	q.data = q.data[:n]
	q.head = 0
}
