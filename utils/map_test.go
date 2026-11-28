package utils

import (
	"sort"
	"sync"
	"sync/atomic"
	"testing"
)

// TestMapNewMap 覆盖 NewMap 的容量参数与初始状态。
func TestMapNewMap(t *testing.T) {
	if m := NewMap[string, int](); m == nil {
		t.Fatal("NewMap 不应返回 nil")
	} else if m.Size() != 0 {
		t.Errorf("NewMap 初始 Size = %d，期望 0", m.Size())
	}

	m := NewMap[string, int](16)
	if m.Size() != 0 {
		t.Errorf("带容量参数的 NewMap 初始 Size = %d，期望 0", m.Size())
	}
	m.Set("a", 1)
	if got := m.MustGet("a"); got != 1 {
		t.Errorf("带容量参数的 NewMap 写入后 MustGet = %d，期望 1", got)
	}

	// 非正数容量按不预分配处理，不应 panic。
	_ = NewMap[string, int](0)
	_ = NewMap[string, int](-1)
}

// TestMapSetGet 覆盖 Set、Get、MustGet、Contains 与 Size。
func TestMapSetGet(t *testing.T) {
	m := NewMap[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("a", 3) // 覆盖旧值

	if got, ok := m.Get("a"); !ok || got != 3 {
		t.Errorf("Get(\"a\") = (%d, %v)，期望 (3, true)", got, ok)
	}
	if got, ok := m.Get("b"); !ok || got != 2 {
		t.Errorf("Get(\"b\") = (%d, %v)，期望 (2, true)", got, ok)
	}
	if got, ok := m.Get("missing"); ok || got != 0 {
		t.Errorf("Get(\"missing\") = (%d, %v)，期望 (0, false)", got, ok)
	}
	if got := m.MustGet("a"); got != 3 {
		t.Errorf("MustGet(\"a\") = %d，期望 3", got)
	}
	if got := m.MustGet("missing"); got != 0 {
		t.Errorf("MustGet(\"missing\") = %d，期望零值 0", got)
	}
	if !m.Contains("a") {
		t.Error("Contains(\"a\") 应为 true")
	}
	if m.Contains("missing") {
		t.Error("Contains(\"missing\") 应为 false")
	}
	if got := m.Size(); got != 2 {
		t.Errorf("Size = %d，期望 2", got)
	}
}

// TestMapSetIfNotExist 覆盖 SetIfNotExist 的首次写入与已存在分支。
func TestMapSetIfNotExist(t *testing.T) {
	m := NewMap[string, int]()

	if !m.SetIfNotExist("a", 1) {
		t.Error("首次 SetIfNotExist 应返回 true")
	}
	if got := m.MustGet("a"); got != 1 {
		t.Errorf("首次 SetIfNotExist 后 MustGet = %d，期望 1", got)
	}
	if m.SetIfNotExist("a", 2) {
		t.Error("已存在的键 SetIfNotExist 应返回 false")
	}
	if got := m.MustGet("a"); got != 1 {
		t.Errorf("已存在的键值被覆盖为 %d，期望保持 1", got)
	}
	if got := m.Size(); got != 1 {
		t.Errorf("Size = %d，期望 1", got)
	}
}

// TestMapGetOrSet 覆盖 GetOrSet 的返回值与“是否为新设置”语义。
func TestMapGetOrSet(t *testing.T) {
	m := NewMap[string, int]()

	value, isNew := m.GetOrSet("a", 1)
	if !isNew || value != 1 {
		t.Errorf("首次 GetOrSet = (%d, %v)，期望 (1, true)", value, isNew)
	}
	value, isNew = m.GetOrSet("a", 2)
	if isNew || value != 1 {
		t.Errorf("重复 GetOrSet = (%d, %v)，期望 (1, false)", value, isNew)
	}
	if got := m.MustGet("a"); got != 1 {
		t.Errorf("GetOrSet 后 MustGet = %d，期望 1", got)
	}
}

// TestMapRemove 覆盖 Remove 的返回值与存在性标志。
func TestMapRemove(t *testing.T) {
	m := NewMap[string, int]()
	m.Set("a", 1)

	value, ok := m.Remove("a")
	if !ok || value != 1 {
		t.Errorf("Remove(\"a\") = (%d, %v)，期望 (1, true)", value, ok)
	}
	if m.Contains("a") {
		t.Error("Remove 后键仍然存在")
	}
	if value, ok := m.Remove("a"); ok || value != 0 {
		t.Errorf("重复 Remove(\"a\") = (%d, %v)，期望 (0, false)", value, ok)
	}
	if value, ok := m.Remove("missing"); ok || value != 0 {
		t.Errorf("Remove(\"missing\") = (%d, %v)，期望 (0, false)", value, ok)
	}
	if got := m.Size(); got != 0 {
		t.Errorf("全部删除后 Size = %d，期望 0", got)
	}
}

// TestMapKeysValues 覆盖 Keys 与 Values 的内容及空 Map 行为。
func TestMapKeysValues(t *testing.T) {
	m := NewMap[string, int]()
	if keys := m.Keys(); len(keys) != 0 {
		t.Errorf("空 Map 的 Keys = %v，期望空切片", keys)
	}
	if values := m.Values(); len(values) != 0 {
		t.Errorf("空 Map 的 Values = %v，期望空切片", values)
	}

	m.Set("b", 2)
	m.Set("a", 1)
	m.Set("c", 3)

	keys := m.Keys()
	sort.Strings(keys)
	if len(keys) != 3 || keys[0] != "a" || keys[1] != "b" || keys[2] != "c" {
		t.Errorf("Keys = %v，期望 [a b c]（排序后）", keys)
	}

	values := m.Values()
	sort.Ints(values)
	if len(values) != 3 || values[0] != 1 || values[1] != 2 || values[2] != 3 {
		t.Errorf("Values = %v，期望 [1 2 3]（排序后）", values)
	}

	// 返回值应是快照，修改 Map 不应影响已取出的切片。
	keys[0] = "modified"
	m.Set("d", 4)
	if got := m.Keys(); len(got) != 4 {
		t.Errorf("新增键后 Keys 长度 = %d，期望 4", len(got))
	}
	if !m.Contains("a") {
		t.Error("Keys 返回值被修改后不应影响 Map 内容")
	}
}

// TestMapClear 覆盖 Clear 的清空效果、清空后复用以及零值 Map 调用。
func TestMapClear(t *testing.T) {
	m := NewMap[string, int](8)
	m.Set("a", 1)
	m.Set("b", 2)

	m.Clear()
	if got := m.Size(); got != 0 {
		t.Errorf("Clear 后 Size = %d，期望 0", got)
	}
	if keys := m.Keys(); len(keys) != 0 {
		t.Errorf("Clear 后 Keys = %v，期望空切片", keys)
	}
	if values := m.Values(); len(values) != 0 {
		t.Errorf("Clear 后 Values = %v，期望空切片", values)
	}

	// 清空后仍可继续写入。
	m.Set("c", 3)
	if got := m.MustGet("c"); got != 3 {
		t.Errorf("Clear 后重新 Set 的值 = %d，期望 3", got)
	}

	// 零值 Map 调用 Clear 不应 panic。
	var zero Map[string, int]
	zero.Clear()
	if got := zero.Size(); got != 0 {
		t.Errorf("零值 Map Clear 后 Size = %d，期望 0", got)
	}
}

// TestMapClone 覆盖 Clone 的独立性与空 Map 克隆。
func TestMapClone(t *testing.T) {
	m := NewMap[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)

	clone := m.Clone()
	if clone == nil {
		t.Fatal("Clone 不应返回 nil")
	}
	if clone == m {
		t.Fatal("Clone 不应返回原 Map 本身")
	}
	if got := clone.Size(); got != 2 {
		t.Errorf("Clone 的 Size = %d，期望 2", got)
	}
	if got := clone.MustGet("a"); got != 1 {
		t.Errorf("Clone 中 a = %d，期望 1", got)
	}

	// 修改副本不应影响原 Map，反之亦然。
	clone.Set("c", 3)
	clone.Remove("a")
	if !m.Contains("a") {
		t.Error("修改 Clone 后原 Map 的键 a 丢失")
	}
	if m.Contains("c") {
		t.Error("修改 Clone 后原 Map 出现了键 c")
	}
	m.Set("d", 4)
	if clone.Contains("d") {
		t.Error("修改原 Map 后 Clone 出现了键 d")
	}

	// 空 Map 与零值 Map 的克隆结果应可用。
	empty := NewMap[string, int]().Clone()
	if got := empty.Size(); got != 0 {
		t.Errorf("空 Map 克隆的 Size = %d，期望 0", got)
	}
	empty.Set("x", 1)
	if got := empty.MustGet("x"); got != 1 {
		t.Errorf("空 Map 克隆写入后 MustGet = %d，期望 1", got)
	}

	var zero Map[string, int]
	zeroClone := zero.Clone()
	if got := zeroClone.Size(); got != 0 {
		t.Errorf("零值 Map 克隆的 Size = %d，期望 0", got)
	}
	zeroClone.Set("y", 2)
	if got := zeroClone.MustGet("y"); got != 2 {
		t.Errorf("零值 Map 克隆写入后 MustGet = %d，期望 2", got)
	}
}

// TestMapRange 覆盖 Range 的完整遍历、提前停止、空 Map 与回调内写入。
func TestMapRange(t *testing.T) {
	m := NewMap[string, int]()
	m.Set("a", 1)
	m.Set("b", 2)
	m.Set("c", 3)

	sum, visited := 0, 0
	m.Range(func(key string, value int) bool {
		sum += value
		visited++
		return true
	})
	if sum != 6 || visited != 3 {
		t.Errorf("Range 遍历结果 sum = %d, visited = %d，期望 6 与 3", sum, visited)
	}

	// 回调返回 false 时应立即停止。
	count := 0
	m.Range(func(key string, value int) bool {
		count++
		return false
	})
	if count != 1 {
		t.Errorf("提前停止时回调次数 = %d，期望 1", count)
	}

	// 空 Map 不应触发回调；nil 回调不应 panic。
	NewMap[string, int]().Range(func(key string, value int) bool {
		t.Error("空 Map 不应触发回调")
		return true
	})
	m.Range(nil)

	// 快照遍历：回调内读写同一个 Map 不应死锁。
	m2 := NewMap[string, int]()
	m2.Set("a", 1)
	m2.Range(func(key string, value int) bool {
		m2.Set("b", value+1)
		if got := m2.MustGet("a"); got != 1 {
			t.Errorf("回调内 MustGet(\"a\") = %d，期望 1", got)
		}
		return true
	})
	if got := m2.MustGet("b"); got != 2 {
		t.Errorf("回调内写入的键 b = %d，期望 2", got)
	}
}

// TestMapZeroValue 覆盖零值 Map（未调用 NewMap）的惰性初始化。
func TestMapZeroValue(t *testing.T) {
	var m Map[string, int]

	// 只读操作在零值上应安全。
	if got := m.Size(); got != 0 {
		t.Errorf("零值 Map Size = %d，期望 0", got)
	}
	if got, ok := m.Get("a"); ok || got != 0 {
		t.Errorf("零值 Map Get = (%d, %v)，期望 (0, false)", got, ok)
	}
	if m.Contains("a") {
		t.Error("零值 Map Contains 应为 false")
	}
	if value, ok := m.Remove("a"); ok || value != 0 {
		t.Errorf("零值 Map Remove = (%d, %v)，期望 (0, false)", value, ok)
	}
	if got := m.MustGet("a"); got != 0 {
		t.Errorf("零值 Map MustGet = %d，期望零值 0", got)
	}

	// 首次 Set 触发惰性初始化，不应 panic。
	m.Set("a", 1)
	if got := m.MustGet("a"); got != 1 {
		t.Errorf("零值 Map Set 后 MustGet = %d，期望 1", got)
	}
	if got := m.Size(); got != 1 {
		t.Errorf("零值 Map Set 后 Size = %d，期望 1", got)
	}
	if !m.SetIfNotExist("b", 2) {
		t.Error("零值 Map SetIfNotExist 新键应返回 true")
	}
	if value, isNew := m.GetOrSet("c", 3); !isNew || value != 3 {
		t.Errorf("零值 Map GetOrSet = (%d, %v)，期望 (3, true)", value, isNew)
	}
}

// TestMapConcurrent 用少量协程验证并发读写与原子语义，不依赖 race 检测。
func TestMapConcurrent(t *testing.T) {
	const (
		writers   = 8
		perWriter = 100
		readers   = 4
	)
	const total = writers * perWriter

	m := NewMap[int, int](total)
	stop := make(chan struct{})

	var writerGroup sync.WaitGroup
	for w := 0; w < writers; w++ {
		writerGroup.Add(1)
		go func(worker int) {
			defer writerGroup.Done()
			for i := 0; i < perWriter; i++ {
				key := worker*perWriter + i
				m.Set(key, key*2)
				if got, ok := m.Get(key); !ok || got != key*2 {
					t.Errorf("协程 %d 写入后 Get(%d) = (%d, %v)，期望 (%d, true)", worker, key, got, ok, key*2)
				}
				if !m.Contains(key) {
					t.Errorf("协程 %d 写入后 Contains(%d) 应为 true", worker, key)
				}
			}
		}(w)
	}

	// 读取协程在写入过程中持续执行各类只读操作，直到写入全部结束。
	var readerGroup sync.WaitGroup
	for r := 0; r < readers; r++ {
		readerGroup.Add(1)
		go func() {
			defer readerGroup.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				_ = m.Size()
				_ = m.Keys()
				_ = m.Values()
				m.Range(func(key int, value int) bool {
					if value != key*2 {
						t.Errorf("Range 读到不一致的键值对：%d -> %d", key, value)
						return false
					}
					return true
				})
			}
		}()
	}

	writerGroup.Wait()
	close(stop)
	readerGroup.Wait()

	if got := m.Size(); got != total {
		t.Errorf("并发写入后 Size = %d，期望 %d", got, total)
	}
	keys := m.Keys()
	if len(keys) != total {
		t.Errorf("并发写入后 Keys 长度 = %d，期望 %d", len(keys), total)
	}
	values := m.Values()
	if len(values) != total {
		t.Errorf("并发写入后 Values 长度 = %d，期望 %d", len(values), total)
	}
	for key, value := range map[int]int{0: 0, 1: 2, total - 1: (total - 1) * 2} {
		if got := m.MustGet(key); got != value {
			t.Errorf("并发写入后 MustGet(%d) = %d，期望 %d", key, got, value)
		}
	}

	// 并发 GetOrSet 同一个新键：判断与写入在同一把锁内，应只有一个协程得到 true。
	const contenders = 32
	var wins atomic.Int32
	var getOrSetGroup sync.WaitGroup
	shared := NewMap[string, int]()
	for i := 0; i < contenders; i++ {
		getOrSetGroup.Add(1)
		go func(value int) {
			defer getOrSetGroup.Done()
			if _, isNew := shared.GetOrSet("only", value); isNew {
				wins.Add(1)
			}
		}(i)
	}
	getOrSetGroup.Wait()
	if got := wins.Load(); got != 1 {
		t.Errorf("并发 GetOrSet 得到 %d 个新设置，期望 1", got)
	}
	if got := shared.Size(); got != 1 {
		t.Errorf("并发 GetOrSet 后 Size = %d，期望 1", got)
	}
}
