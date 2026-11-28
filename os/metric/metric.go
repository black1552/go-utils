// Package metric 提供并发安全的指标计数器，用于在进程内累计和读取计数器值。
//
// 所有导出方法均由 sync.RWMutex 保护，可以被多个 goroutine 同时调用：
// Add、Inc、Set、Reset 使用写锁，Get、Snapshot、Len 使用读锁。
// 计数器以 map[string]int64 存储，键不存在时按 0 处理。
//
// Metric 的零值可以直接使用，无需先调用 New；New 只是创建空计数器的便捷方式。
package metric

import "sync"

// Metric 是一个并发安全的指标计数器集合，在内部 map 上使用读写锁保证并发安全。
//
// Metric 的零值即可使用，可以按值声明后通过指针调用方法：
//
// 示例：
//
//	var m metric.Metric
//	m.Inc("requests")
type Metric struct {
	mu     sync.RWMutex
	values map[string]int64
}

// New 创建一个空的指标计数器。
//
// 返回的 Metric 与零值 Metric 等价，可以直接使用。
//
// 示例：
//
//	m := metric.New()
//	m.Inc("requests")
func New() *Metric {
	return &Metric{}
}

// Add 将 name 对应的计数值增加 delta。
//
// 当 name 不存在时从 0 开始累加，因此 delta 为负数时结果也可以为负数。
//
// 示例：
//
//	m := metric.New()
//	m.Add("requests", 3)
//	m.Add("requests", -1)
func (m *Metric) Add(name string, delta int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	m.values[name] += delta
}

// Inc 将 name 对应的计数值加 1，等价于 Add(name, 1)。
//
// 当 name 不存在时从 0 开始，调用后计数值为 1。
//
// 示例：
//
//	m := metric.New()
//	m.Inc("requests")
func (m *Metric) Inc(name string) {
	m.Add(name, 1)
}

// Set 将 name 对应的计数值设置为 value，无论 name 之前是否存在。
//
// 示例：
//
//	m := metric.New()
//	m.Set("temperature", 42)
func (m *Metric) Set(name string, value int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.init()
	m.values[name] = value
}

// Get 返回 name 对应的计数值，name 不存在时返回 0。
//
// 示例：
//
//	m := metric.New()
//	m.Set("requests", 10)
//	n := m.Get("requests")
func (m *Metric) Get(name string) int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.values[name]
}

// Snapshot 返回当前所有计数器的副本，后续对 Metric 的修改不会影响已返回的 map，
// 修改返回的 map 也不会影响 Metric 本身。
//
// 计数器为空时返回一个空但非 nil 的 map。
//
// 示例：
//
//	m := metric.New()
//	m.Inc("requests")
//	snapshot := m.Snapshot()
func (m *Metric) Snapshot() map[string]int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := make(map[string]int64, len(m.values))
	for name, value := range m.values {
		snapshot[name] = value
	}
	return snapshot
}

// Reset 清空所有计数器，调用后 Len 返回 0，任何键的 Get 都返回 0。
//
// Reset 之后 Metric 仍然可以继续使用。
//
// 示例：
//
//	m := metric.New()
//	m.Inc("requests")
//	m.Reset()
func (m *Metric) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.values = nil
}

// Len 返回当前存在不同名称的计数器数量，即内部 map 的键数量。
//
// 示例：
//
//	m := metric.New()
//	m.Inc("requests")
//	m.Inc("errors")
//	n := m.Len()
func (m *Metric) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.values)
}

// init 在已持有写锁的前提下初始化内部 map，使零值 Metric 可以直接使用。
func (m *Metric) init() {
	if m.values == nil {
		m.values = make(map[string]int64)
	}
}
