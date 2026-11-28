// Package pool 提供并发安全的泛型对象池。
package pool

import "sync"

// Pool 是并发安全的泛型对象池。
// Put 回收对象，Get 取出对象；池为空时 Get 调用构造函数创建新对象。
// 零值 Pool 没有构造函数，池为空时 Get 返回 T 的零值。
// Pool 在首次使用后不应被复制。
//
// 示例：
//
//	p := pool.New(func() []byte { return make([]byte, 0, 1024) })
//	buf := p.Get()
//	p.Put(buf)
type Pool[T any] struct {
	mu    sync.Mutex
	items []T
	newFn func() T
	max   int
}

// New 创建并返回一个对象池。
// newFn 用于在池为空时创建新对象，可以为 nil。
// max 为可选参数，表示池中最多缓存的对象数量；省略、为 0 或为负数表示不限制数量，
// 传入多个值时只使用第一个。
//
// 示例：
//
//	p := pool.New(func() *bytes.Buffer { return new(bytes.Buffer) }, 64)
func New[T any](newFn func() T, max ...int) *Pool[T] {
	p := &Pool[T]{newFn: newFn}
	if len(max) > 0 {
		p.max = max[0]
	}
	return p
}

// Get 从池中取出一个对象。
// 池为空时调用构造函数创建新对象；若构造函数为 nil，则返回 T 的零值。
// Get 优先取出最近一次 Put 的对象，即池按后进先出的顺序复用对象。
//
// 示例：
//
//	v := p.Get()
func (p *Pool[T]) Get() T {
	p.mu.Lock()
	n := len(p.items)
	if n > 0 {
		v := p.items[n-1]
		var zero T
		p.items[n-1] = zero
		p.items = p.items[:n-1]
		p.mu.Unlock()
		return v
	}
	newFn := p.newFn
	p.mu.Unlock()

	if newFn == nil {
		var zero T
		return zero
	}
	return newFn()
}

// Put 将对象 v 放回池中以便后续复用。
// 若池已设置数量上限且已满，则丢弃 v。
//
// 示例：
//
//	p.Put(buf)
func (p *Pool[T]) Put(v T) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.max > 0 && len(p.items) >= p.max {
		return
	}
	p.items = append(p.items, v)
}

// Len 返回池中当前缓存的对象数量。
//
// 示例：
//
//	n := p.Len()
func (p *Pool[T]) Len() int {
	p.mu.Lock()
	defer p.mu.Unlock()

	return len(p.items)
}

// Clear 移除池中缓存的全部对象，已取出的对象不受影响。
//
// 示例：
//
//	p.Clear()
func (p *Pool[T]) Clear() {
	p.mu.Lock()
	defer p.mu.Unlock()

	clear(p.items)
	p.items = nil
}
