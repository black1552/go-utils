package metric

import (
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	m := New()
	if m == nil {
		t.Fatal("New() 返回了 nil")
	}
	if got := m.Len(); got != 0 {
		t.Fatalf("New() 的 Len() = %d, want 0", got)
	}
	if got := m.Get("missing"); got != 0 {
		t.Fatalf("New() 的 Get(missing) = %d, want 0", got)
	}
}

func TestAdd(t *testing.T) {
	m := New()

	m.Add("requests", 3)
	if got := m.Get("requests"); got != 3 {
		t.Fatalf("Add(requests, 3) 后 Get(requests) = %d, want 3", got)
	}

	m.Add("requests", -1)
	if got := m.Get("requests"); got != 2 {
		t.Fatalf("再 Add(requests, -1) 后 Get(requests) = %d, want 2", got)
	}

	m.Add("errors", 5)
	if got := m.Get("errors"); got != 5 {
		t.Fatalf("Add(errors, 5) 后 Get(errors) = %d, want 5", got)
	}
	if got := m.Get("requests"); got != 2 {
		t.Fatalf("累加 errors 不应影响 requests，Get(requests) = %d, want 2", got)
	}
}

func TestAddFromZero(t *testing.T) {
	m := New()

	m.Add("negative", -4)
	if got := m.Get("negative"); got != -4 {
		t.Fatalf("不存在的键 Add(-4) 后 Get(negative) = %d, want -4", got)
	}

	m.Add("zero", 0)
	if got := m.Get("zero"); got != 0 {
		t.Fatalf("Add(zero, 0) 后 Get(zero) = %d, want 0", got)
	}
	if got := m.Len(); got != 2 {
		t.Fatalf("Add 后 Len() = %d, want 2", got)
	}
}

func TestInc(t *testing.T) {
	m := New()

	for i := 1; i <= 3; i++ {
		m.Inc("requests")
		if got := m.Get("requests"); got != int64(i) {
			t.Fatalf("第 %d 次 Inc 后 Get(requests) = %d, want %d", i, got, i)
		}
	}

	m.Inc("errors")
	if got := m.Get("errors"); got != 1 {
		t.Fatalf("Inc(errors) 后 Get(errors) = %d, want 1", got)
	}
	if got := m.Get("requests"); got != 3 {
		t.Fatalf("Inc(errors) 不应影响 requests，Get(requests) = %d, want 3", got)
	}
}

func TestSet(t *testing.T) {
	m := New()

	m.Set("temperature", 42)
	if got := m.Get("temperature"); got != 42 {
		t.Fatalf("Set(temperature, 42) 后 Get(temperature) = %d, want 42", got)
	}

	m.Set("temperature", -7)
	if got := m.Get("temperature"); got != -7 {
		t.Fatalf("Set(temperature, -7) 后 Get(temperature) = %d, want -7", got)
	}

	m.Inc("temperature")
	if got := m.Get("temperature"); got != -6 {
		t.Fatalf("Set 后 Inc 的 Get(temperature) = %d, want -6", got)
	}

	if got := m.Len(); got != 1 {
		t.Fatalf("重复 Set 同一个键后 Len() = %d, want 1", got)
	}
}

func TestGetMissing(t *testing.T) {
	m := New()

	if got := m.Get("missing"); got != 0 {
		t.Fatalf("Get(missing) = %d, want 0", got)
	}

	m.Set("exists", 10)
	if got := m.Get("missing"); got != 0 {
		t.Fatalf("存在其它键时 Get(missing) = %d, want 0", got)
	}
}

func TestConcurrentAdd(t *testing.T) {
	const (
		goroutines = 100
		increments = 1000
	)

	m := New()
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				m.Inc("requests")
				m.Add("bytes", 2)
			}
		}()
	}
	wg.Wait()

	want := int64(goroutines * increments)
	if got := m.Get("requests"); got != want {
		t.Fatalf("并发 Inc 后 Get(requests) = %d, want %d", got, want)
	}
	if got := m.Get("bytes"); got != want*2 {
		t.Fatalf("并发 Add 后 Get(bytes) = %d, want %d", got, want*2)
	}
}

func TestConcurrentMixed(t *testing.T) {
	m := New()
	m.Set("requests", 0)

	var wg sync.WaitGroup
	wg.Add(4)

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			m.Inc("requests")
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			m.Set("temperature", int64(i))
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			m.Get("requests")
			m.Len()
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			snapshot := m.Snapshot()
			if snapshot == nil {
				t.Error("Snapshot() 返回了 nil")
				return
			}
		}
	}()

	wg.Wait()

	if got := m.Get("requests"); got != 1000 {
		t.Fatalf("并发混合操作后 Get(requests) = %d, want 1000", got)
	}
	if got := m.Len(); got != 2 {
		t.Fatalf("并发混合操作后 Len() = %d, want 2", got)
	}
}

func TestSnapshotCopy(t *testing.T) {
	m := New()
	m.Set("requests", 1)
	m.Set("errors", 2)

	snapshot := m.Snapshot()
	if got := snapshot["requests"]; got != 1 {
		t.Fatalf("Snapshot()[requests] = %d, want 1", got)
	}
	if got := snapshot["errors"]; got != 2 {
		t.Fatalf("Snapshot()[errors] = %d, want 2", got)
	}

	// 修改快照不应影响 Metric。
	snapshot["requests"] = 100
	snapshot["added"] = 3
	if got := m.Get("requests"); got != 1 {
		t.Fatalf("修改快照后 Get(requests) = %d, want 1", got)
	}
	if got := m.Len(); got != 2 {
		t.Fatalf("修改快照后 Len() = %d, want 2", got)
	}

	// 修改 Metric 不应影响已生成的快照。
	m.Inc("requests")
	m.Set("bytes", 9)
	if got := snapshot["requests"]; got != 100 {
		t.Fatalf("Metric 修改后快照中的 requests = %d, want 100", got)
	}
	if _, ok := snapshot["bytes"]; ok {
		t.Fatal("Metric 新增的键不应出现在旧快照中")
	}
	if got := m.Get("requests"); got != 2 {
		t.Fatalf("Metric 修改后 Get(requests) = %d, want 2", got)
	}
}

func TestSnapshotEmpty(t *testing.T) {
	m := New()

	snapshot := m.Snapshot()
	if snapshot == nil {
		t.Fatal("空计数器的 Snapshot() 返回了 nil")
	}
	if len(snapshot) != 0 {
		t.Fatalf("空计数器的 Snapshot() 长度 = %d, want 0", len(snapshot))
	}

	snapshot["key"] = 1
	if got := m.Len(); got != 0 {
		t.Fatalf("修改空快照后 Len() = %d, want 0", got)
	}
}

func TestReset(t *testing.T) {
	m := New()
	m.Inc("requests")
	m.Add("errors", 5)
	m.Set("temperature", 42)

	m.Reset()
	if got := m.Len(); got != 0 {
		t.Fatalf("Reset() 后 Len() = %d, want 0", got)
	}
	if got := m.Get("requests"); got != 0 {
		t.Fatalf("Reset() 后 Get(requests) = %d, want 0", got)
	}
	if got := len(m.Snapshot()); got != 0 {
		t.Fatalf("Reset() 后 Snapshot() 长度 = %d, want 0", got)
	}

	// Reset 之后仍可继续使用。
	m.Inc("requests")
	if got := m.Get("requests"); got != 1 {
		t.Fatalf("Reset() 后再 Inc 的 Get(requests) = %d, want 1", got)
	}
}

func TestLen(t *testing.T) {
	m := New()
	if got := m.Len(); got != 0 {
		t.Fatalf("New() 的 Len() = %d, want 0", got)
	}

	m.Set("a", 1)
	m.Set("b", 2)
	if got := m.Len(); got != 2 {
		t.Fatalf("设置两个键后 Len() = %d, want 2", got)
	}

	m.Set("a", 3)
	m.Add("a", 4)
	m.Inc("a")
	if got := m.Len(); got != 2 {
		t.Fatalf("重复操作已有键后 Len() = %d, want 2", got)
	}

	m.Set("c", 5)
	if got := m.Len(); got != 3 {
		t.Fatalf("新增第三个键后 Len() = %d, want 3", got)
	}
}

func TestZeroValue(t *testing.T) {
	var m Metric

	if got := m.Get("missing"); got != 0 {
		t.Fatalf("零值 Get(missing) = %d, want 0", got)
	}
	if got := m.Len(); got != 0 {
		t.Fatalf("零值 Len() = %d, want 0", got)
	}
	snapshot := m.Snapshot()
	if snapshot == nil {
		t.Fatal("零值 Snapshot() 返回了 nil")
	}
	if len(snapshot) != 0 {
		t.Fatalf("零值 Snapshot() 长度 = %d, want 0", len(snapshot))
	}

	m.Inc("requests")
	m.Add("bytes", 10)
	m.Set("temperature", -3)
	if got := m.Get("requests"); got != 1 {
		t.Fatalf("零值 Inc 后 Get(requests) = %d, want 1", got)
	}
	if got := m.Get("bytes"); got != 10 {
		t.Fatalf("零值 Add 后 Get(bytes) = %d, want 10", got)
	}
	if got := m.Get("temperature"); got != -3 {
		t.Fatalf("零值 Set 后 Get(temperature) = %d, want -3", got)
	}
	if got := m.Len(); got != 3 {
		t.Fatalf("零值写入三个键后 Len() = %d, want 3", got)
	}

	m.Reset()
	if got := m.Len(); got != 0 {
		t.Fatalf("零值 Reset() 后 Len() = %d, want 0", got)
	}
	m.Inc("requests")
	if got := m.Get("requests"); got != 1 {
		t.Fatalf("零值 Reset() 后再 Inc 的 Get(requests) = %d, want 1", got)
	}
}
