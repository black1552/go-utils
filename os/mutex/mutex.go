// Package mutex 提供进程级的命名互斥锁。
//
// 所有函数共享同一个包级注册表：名称相同的锁在整个进程内互斥，名称不同
// 的锁互不影响。锁会在首次使用名称时惰性创建，并由注册表持有，调用方
// 不需要自己管理锁对象。
//
// 本包只保证同一进程内的互斥，不能用于跨进程同步。
package mutex

import "sync"

var (
	// registryMu 保护 registry，使同名锁的查找与创建保持原子。
	registryMu sync.Mutex
	// registry 保存所有命名锁，锁在首次使用名称时创建。
	registry = make(map[string]*sync.RWMutex)
)

// lock 返回 name 对应的全局锁，name 不存在时先创建再返回。
func lock(name string) *sync.RWMutex {
	registryMu.Lock()
	defer registryMu.Unlock()

	if mu, ok := registry[name]; ok {
		return mu
	}
	mu := &sync.RWMutex{}
	registry[name] = mu
	return mu
}

// Lock 获取 name 对应的全局写锁，name 不存在时会先惰性创建。
//
// 如果同一 name 的读锁或写锁已被其它 goroutine 持有，Lock 会阻塞，直到
// 锁可用。不同 name 之间的调用互不阻塞。
//
// 示例：
//
//	mutex.Lock("job:cleanup")
//	defer mutex.Unlock("job:cleanup")
func Lock(name string) {
	lock(name).Lock()
}

// Unlock 释放 name 对应的全局写锁。
//
// 当 name 不存在时，Unlock 直接返回，不会 panic，因此对从未加锁的名称
// 执行解锁是安全的。name 存在但当前未持有对应的写锁时，调用仍会触发
// sync.RWMutex 的非法解锁 panic，所以 Unlock 应与 Lock 或 TryLock 配对。
//
// 示例：
//
//	mutex.Lock("job:cleanup")
//	mutex.Unlock("job:cleanup")
func Unlock(name string) {
	registryMu.Lock()
	mu, ok := registry[name]
	registryMu.Unlock()
	if ok {
		mu.Unlock()
	}
}

// TryLock 尝试获取 name 对应的全局写锁，但不会阻塞。
//
// 获取成功返回 true；如果同一 name 的读锁或写锁已被持有则返回 false。
// name 不存在时会惰性创建该锁，即使获取失败，锁也会保留在注册表中。
//
// 示例：
//
//	if mutex.TryLock("job:report") {
//		defer mutex.Unlock("job:report")
//	}
func TryLock(name string) bool {
	return lock(name).TryLock()
}

// RLock 获取 name 对应的全局读锁，name 不存在时会先惰性创建。
//
// 同一 name 的读锁可被多个 goroutine 同时持有；只要读锁尚未全部释放，
// 写锁就会阻塞。不同 name 之间的调用互不阻塞。
//
// 示例：
//
//	mutex.RLock("config")
//	defer mutex.RUnlock("config")
func RLock(name string) {
	lock(name).RLock()
}

// RUnlock 释放 name 对应的全局读锁。
//
// 当 name 不存在时，RUnlock 直接返回，不会 panic，因此对从未加锁的名称
// 执行解锁是安全的。name 存在但当前未持有对应的读锁时，调用仍会触发
// sync.RWMutex 的非法解锁 panic，所以 RUnlock 应与 RLock 配对使用。
//
// 示例：
//
//	mutex.RLock("config")
//	mutex.RUnlock("config")
func RUnlock(name string) {
	registryMu.Lock()
	mu, ok := registry[name]
	registryMu.Unlock()
	if ok {
		mu.RUnlock()
	}
}
