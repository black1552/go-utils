package utils

import (
	"sync"
)

// 本文件提供并发安全的泛型 map，全部基于 Go 标准库实现，不依赖第三方库。
//
// 对应 GoFrame container/gmap 的核心能力（gmap.Map），并做了泛型化：
//   - 键类型 K 需满足 comparable，值类型 V 可为任意类型；
//   - 内部使用 sync.RWMutex 保护内置 map，读操作取读锁、写操作取写锁；
//   - 零值可直接使用，首次写入时惰性初始化内部 map。
//
// 与 gmap 的差异：不支持自定义哈希函数，也不做键的类型无关比较，
// 因此不存在 gmap 中因 interface{} 键类型差异导致的取值歧义。

// Map 是并发安全的泛型 map。
//
// 内部使用 sync.RWMutex 与 map[K]V，所有导出方法都可以被多个协程同时调用。
// Map 的零值可以直接使用：首次 Set 时会惰性创建内部 map，无需先调用 NewMap。
// 注意：Map 内部含有锁，首次使用后不应再被拷贝，需要副本时请使用 Clone。
type Map[K comparable, V any] struct {
	// mu 保护 data 的并发读写。
	mu sync.RWMutex
	// data 保存实际数据，零值或 NewMap 未预分配时为 nil。
	data map[K]V
}

// NewMap 创建并返回一个并发安全的 Map。
//
// 可选参数 size 用于预分配内部 map 的容量，可减少大量写入时的扩容开销；
// 不传 size 或传入非正数时不做预分配。
//
// 示例：
//
//	m := utils.NewMap[string, int]()    // 不预分配
//	n := utils.NewMap[string, int](64)  // 预留 64 个元素的容量
//	m.Set("apple", 1)
func NewMap[K comparable, V any](size ...int) *Map[K, V] {
	m := &Map[K, V]{}
	if len(size) > 0 && size[0] > 0 {
		m.data = make(map[K]V, size[0])
	}
	return m
}

// Set 设置指定键的值，键已存在时直接覆盖旧值。
//
// 接收者为零值（未调用 NewMap）时会惰性创建内部 map，因此不会 panic。
//
// 示例：
//
//	m := utils.NewMap[string, int]()
//	m.Set("apple", 1)
//	m.Set("apple", 2) // 覆盖旧值，最终值为 2
func (m *Map[K, V]) Set(key K, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 零值 Map 没有内部 map，这里统一走惰性初始化入口。
	m.setLocked(key, value)
}

// SetIfNotExist 仅当键不存在时设置值。
//
// 键不存在并成功写入时返回 true；键已存在时保持原值不变并返回 false。
// 判断与写入在同一把写锁内完成，并发调用时只有一个协程会得到 true。
//
// 示例：
//
//	m := utils.NewMap[string, int]()
//	ok := m.SetIfNotExist("apple", 1) // true
//	ok = m.SetIfNotExist("apple", 2)  // false，原值仍为 1
func (m *Map[K, V]) SetIfNotExist(key K, value V) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.data[key]; ok {
		return false
	}
	m.setLocked(key, value)
	return true
}

// Get 获取指定键的值，并返回该键是否存在。
//
// 键不存在时返回 V 的零值与 false。
//
// 示例：
//
//	value, ok := m.Get("apple") // 不存在时 ok 为 false，value 为零值
func (m *Map[K, V]) Get(key K) (V, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.data[key]
	return value, ok
}

// GetOrSet 获取指定键的值，键不存在时先设置再返回。
//
// 返回值为当前值与“是否为新设置”：键已存在时返回旧值与 false；
// 键不存在时写入传入值并返回该值与 true。判断与写入在同一把写锁内完成，
// 并发调用同一个新键时只有一个协程会得到 true。
//
// 示例：
//
//	value, isNew := m.GetOrSet("apple", 1) // 不存在：value 为 1，isNew 为 true
//	value, isNew = m.GetOrSet("apple", 2)  // 已存在：value 为 1，isNew 为 false
func (m *Map[K, V]) GetOrSet(key K, value V) (V, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if old, ok := m.data[key]; ok {
		return old, false
	}
	m.setLocked(key, value)
	return value, true
}

// MustGet 获取指定键的值，键不存在时返回 V 的零值。
//
// 与 Get 的区别是不返回存在性标志，适用于能够接受零值兜底的场景。
//
// 示例：
//
//	count := m.MustGet("apple") // 不存在时得到 int 的零值 0
func (m *Map[K, V]) MustGet(key K) V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.data[key]
}

// Remove 删除指定键，并返回被删除的值与是否存在。
//
// 键不存在时不修改 Map，返回 V 的零值与 false。
//
// 示例：
//
//	value, ok := m.Remove("apple") // 存在时返回旧值与 true
func (m *Map[K, V]) Remove(key K) (V, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.data[key]
	if ok {
		delete(m.data, key)
	}
	return value, ok
}

// Contains 判断指定键是否存在。
//
// 示例：
//
//	ok := m.Contains("apple")
func (m *Map[K, V]) Contains(key K) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.data[key]
	return ok
}

// Size 返回当前键值对的数量。
//
// 示例：
//
//	count := m.Size()
func (m *Map[K, V]) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.data)
}

// Keys 返回所有键组成的切片，顺序不保证。
//
// 返回值是当前键的快照，后续对 Map 的修改不会影响它；Map 为空时返回空切片。
//
// 示例：
//
//	keys := m.Keys() // 例如 ["apple", "banana"]，顺序不保证
func (m *Map[K, V]) Keys() []K {
	m.mu.RLock()
	defer m.mu.RUnlock()
	keys := make([]K, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

// Values 返回所有值组成的切片，顺序不保证，且与 Keys 的顺序不一定对应。
//
// 返回值是当前值的快照，后续对 Map 的修改不会影响它；Map 为空时返回空切片。
//
// 示例：
//
//	values := m.Values() // 例如 [1, 2, 3]，顺序不保证
func (m *Map[K, V]) Values() []V {
	m.mu.RLock()
	defer m.mu.RUnlock()
	values := make([]V, 0, len(m.data))
	for _, value := range m.data {
		values = append(values, value)
	}
	return values
}

// Clear 清空 Map 中的所有键值对。
//
// 清空后 Map 仍然可用，内部 map 的容量会被保留；对零值 Map 调用同样安全。
//
// 示例：
//
//	m.Clear()
//	count := m.Size() // 0
func (m *Map[K, V]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 内置 clear 对 nil map 也是安全的，无需额外判空。
	clear(m.data)
}

// Clone 返回当前 Map 的浅拷贝。
//
// 新 Map 拥有独立的内部 map 与锁，修改副本不会影响原 Map；
// 但值 V 本身不会被深拷贝，若 V 为指针、切片、map 等引用类型，副本与原 Map 共享底层数据。
// 对零值 Map 调用返回一个可用的空 Map。
//
// 示例：
//
//	clone := m.Clone()
//	clone.Set("apple", 100) // 不会影响原 Map
func (m *Map[K, V]) Clone() *Map[K, V] {
	m.mu.RLock()
	defer m.mu.RUnlock()
	clone := &Map[K, V]{}
	if m.data != nil {
		clone.data = make(map[K]V, len(m.data))
		for key, value := range m.data {
			clone.data[key] = value
		}
	}
	return clone
}

// Range 遍历 Map，对每个键值对调用 f；f 返回 false 时立即停止遍历。
//
// 实现选择“快照遍历”：先在读锁内把键值对复制到临时切片，释放锁后再逐个回调。
// 这样做的原因是 sync.RWMutex 不可重入，若在锁内回调，f 中读写同一个 Map 会直接死锁；
// 代价是遍历期间其他协程的增删改不会反映到本次遍历中，即 f 看到的是调用 Range 那一刻的一致性视图。
// 若需要在回调中观察其他协程的修改，请在回调外自行加锁，或先用 Keys 取得键快照后逐个访问。
//
// 示例：
//
//	m.Range(func(key string, value int) bool {
//	    fmt.Println(key, value)
//	    return true // 返回 false 可提前结束遍历
//	})
func (m *Map[K, V]) Range(f func(key K, value V) bool) {
	if f == nil {
		return
	}
	// 快照元素类型定义在函数内部，避免为遍历额外引入包级类型。
	type entry struct {
		key   K
		value V
	}
	m.mu.RLock()
	entries := make([]entry, 0, len(m.data))
	for key, value := range m.data {
		entries = append(entries, entry{key: key, value: value})
	}
	m.mu.RUnlock()
	for _, item := range entries {
		if !f(item.key, item.value) {
			return
		}
	}
}

// setLocked 在已持有写锁的前提下写入键值，并在 data 为 nil 时惰性初始化。
func (m *Map[K, V]) setLocked(key K, value V) {
	if m.data == nil {
		m.data = make(map[K]V)
	}
	m.data[key] = value
}
