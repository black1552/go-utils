// Package mlock 提供按名称管理的进程内读写锁。
//
// Locker 会为每个名称惰性创建一把 *sync.RWMutex：同一名称的写锁之间互斥，
// 写锁与读锁之间也互斥，而不同名称的锁互不影响。不同 Locker 实例之间的
// 同名锁同样互不影响。
//
// 本包只保证同一进程内的互斥，不能用于跨进程同步。
package mlock

import "sync"

// Locker 管理一组按名称隔离的读写锁，可被多个 goroutine 并发使用。
//
// Locker 的零值可以直接使用，New 返回已完成初始化的实例。首次使用某个
// 名称时才会创建对应的锁。Locker 在首次使用后不应再被复制。
//
// 示例：
//
//	locker := mlock.New()
//	locker.Lock("user:42")
//	defer locker.Unlock("user:42")
type Locker struct {
	mu    sync.Mutex
	locks map[string]*sync.RWMutex
}

// New 创建一个空的命名锁管理器。
//
// 新实例不包含任何命名锁，调用 Lock、RLock 或 TryLock 时才会按需创建。
//
// 示例：
//
//	locker := mlock.New()
//	locker.Lock("user:42")
//	locker.Unlock("user:42")
func New() *Locker {
	return &Locker{locks: make(map[string]*sync.RWMutex)}
}

// lock 返回 key 对应的锁，key 不存在时先创建再返回。
func (l *Locker) lock(key string) *sync.RWMutex {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.locks == nil {
		l.locks = make(map[string]*sync.RWMutex)
	}
	if mu, ok := l.locks[key]; ok {
		return mu
	}
	mu := &sync.RWMutex{}
	l.locks[key] = mu
	return mu
}

// Lock 获取 key 对应的写锁，锁不存在时会先惰性创建。
//
// 如果同一 key 的读锁或写锁已被其它 goroutine 持有，Lock 会阻塞，直到
// 锁可用。不同 key 之间的调用互不阻塞。
//
// 示例：
//
//	locker := mlock.New()
//	locker.Lock("order:1001")
//	defer locker.Unlock("order:1001")
func (l *Locker) Lock(key string) {
	l.lock(key).Lock()
}

// Unlock 释放 key 对应的写锁。
//
// 当 key 不存在时，Unlock 直接返回，不会 panic。key 存在但当前未持有
// 对应的写锁时，调用仍会触发 sync.RWMutex 的非法解锁 panic，因此
// Unlock 只能与成功的 Lock 或 TryLock 配对使用。
//
// 示例：
//
//	locker := mlock.New()
//	locker.Lock("order:1001")
//	locker.Unlock("order:1001")
func (l *Locker) Unlock(key string) {
	l.mu.Lock()
	mu, ok := l.locks[key]
	l.mu.Unlock()
	if ok {
		mu.Unlock()
	}
}

// TryLock 尝试获取 key 对应的写锁，但不会阻塞。
//
// 获取成功返回 true；如果同一 key 的读锁或写锁已被持有则返回 false。
// key 不存在时会惰性创建该锁，即使获取失败，锁也会保留在管理器中。
//
// 示例：
//
//	locker := mlock.New()
//	if locker.TryLock("report") {
//		defer locker.Unlock("report")
//	}
func (l *Locker) TryLock(key string) bool {
	return l.lock(key).TryLock()
}

// RLock 获取 key 对应的读锁，锁不存在时会先惰性创建。
//
// 同一 key 的读锁可被多个 goroutine 同时持有；只要读锁尚未全部释放，
// 写锁就会阻塞。不同 key 之间的调用互不阻塞。
//
// 示例：
//
//	locker := mlock.New()
//	locker.RLock("config")
//	defer locker.RUnlock("config")
func (l *Locker) RLock(key string) {
	l.lock(key).RLock()
}

// RUnlock 释放 key 对应的读锁。
//
// 当 key 不存在时，RUnlock 直接返回，不会 panic。key 存在但当前未持有
// 对应的读锁时，调用仍会触发 sync.RWMutex 的非法解锁 panic，因此
// RUnlock 只能与成功的 RLock 配对使用。
//
// 示例：
//
//	locker := mlock.New()
//	locker.RLock("config")
//	locker.RUnlock("config")
func (l *Locker) RUnlock(key string) {
	l.mu.Lock()
	mu, ok := l.locks[key]
	l.mu.Unlock()
	if ok {
		mu.RUnlock()
	}
}

// Remove 从管理器中移除 key 对应的锁，并报告该 key 是否存在。
//
// 移除一个不存在的 key 时返回 false。Remove 只删除注册关系，不会尝试
// 获取或释放锁，因此应确保没有 goroutine 正在持有或等待该 key 时再调用；
// 否则等待中的 goroutine 可能继续阻塞在旧锁上，而后续 Lock 会创建新锁。
//
// 示例：
//
//	locker := mlock.New()
//	locker.Lock("user:42")
//	locker.Unlock("user:42")
//	locker.Remove("user:42")
func (l *Locker) Remove(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if _, ok := l.locks[key]; !ok {
		return false
	}
	delete(l.locks, key)
	return true
}
