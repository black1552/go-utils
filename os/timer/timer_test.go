package timer

import (
	"sync/atomic"
	"testing"
	"time"
)

const (
	testInterval = 10 * time.Millisecond
	waitTimeout  = 2 * time.Second
)

// waitFor 在超时时间内轮询条件，避免测试因调度抖动而偶发失败。
func waitFor(t *testing.T, condition func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("等待超时：%s", message)
}

func TestAddPeriodic(t *testing.T) {
	var count atomic.Int64
	entry := Add(testInterval, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	if !entry.IsRunning() {
		t.Fatal("Add() 后任务应处于运行状态")
	}

	waitFor(t, func() bool {
		return count.Load() >= 3
	}, "周期任务至少触发 3 次")

	entry.Stop()
	if entry.IsRunning() {
		t.Fatal("Stop() 后任务不应处于运行状态")
	}
	entry.Stop() // 重复停止应当安全

	// 等待可能已经开始执行的回调结束，再确认没有新的触发。
	time.Sleep(30 * time.Millisecond)
	stopped := count.Load()
	time.Sleep(80 * time.Millisecond)
	if got := count.Load(); got != stopped {
		t.Fatalf("Stop() 后任务仍在触发：%d -> %d", stopped, got)
	}
}

func TestAddInvalid(t *testing.T) {
	job := func() {}
	cases := []struct {
		name  string
		entry *Entry
	}{
		{"间隔为 0", Add(0, job)},
		{"间隔为负数", Add(-time.Millisecond, job)},
		{"周期任务回调为 nil", Add(testInterval, nil)},
		{"延迟为 0", AddOnce(0, job)},
		{"延迟为负数", AddOnce(-time.Millisecond, job)},
		{"一次性任务回调为 nil", AddOnce(testInterval, nil)},
	}
	for _, c := range cases {
		if c.entry != nil {
			t.Errorf("%s: Add 返回了非 nil 的 Entry", c.name)
		}
	}
}

func TestAddOnce(t *testing.T) {
	var count atomic.Int64
	entry := AddOnce(20*time.Millisecond, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("AddOnce() 返回了 nil")
	}
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() == 1 && !entry.IsRunning()
	}, "一次性任务触发一次后应自动停止")

	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != 1 {
		t.Fatalf("一次性任务触发次数 = %d, want 1", got)
	}
}

func TestResetRunning(t *testing.T) {
	var count atomic.Int64
	entry := Add(20*time.Millisecond, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() >= 2
	}, "周期任务至少触发 2 次")

	entry.Reset(10 * time.Millisecond)
	if !entry.IsRunning() {
		t.Fatal("Reset() 后任务应保持运行状态")
	}

	before := count.Load()
	waitFor(t, func() bool {
		return count.Load() >= before+2
	}, "Reset() 后周期任务应继续触发")
}

func TestResetRestart(t *testing.T) {
	var count atomic.Int64
	entry := Add(20*time.Millisecond, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() >= 1
	}, "周期任务至少触发 1 次")

	entry.Stop()
	// 等待执行循环退出，避免旧循环在重启后继续回调。
	time.Sleep(30 * time.Millisecond)
	if entry.IsRunning() {
		t.Fatal("Stop() 后任务不应处于运行状态")
	}

	base := count.Load()
	entry.Reset(10 * time.Millisecond)
	if !entry.IsRunning() {
		t.Fatal("已停止的任务 Reset() 后应重新运行")
	}
	waitFor(t, func() bool {
		return count.Load() >= base+2
	}, "Reset() 应重新启动周期任务")
}

func TestResetOnceAfterFired(t *testing.T) {
	var count atomic.Int64
	entry := AddOnce(20*time.Millisecond, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("AddOnce() 返回了 nil")
	}
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() == 1 && !entry.IsRunning()
	}, "一次性任务应触发一次并自动停止")

	entry.Reset(10 * time.Millisecond)
	if !entry.IsRunning() {
		t.Fatal("已触发的一次性任务 Reset() 后应重新运行")
	}
	waitFor(t, func() bool {
		return count.Load() == 2
	}, "Reset() 后一次性任务应再次触发")

	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != 2 {
		t.Fatalf("Reset() 后一次性任务触发次数 = %d, want 2", got)
	}
}

func TestResetInvalid(t *testing.T) {
	var count atomic.Int64
	entry := Add(testInterval, func() {
		count.Add(1)
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() >= 1
	}, "周期任务至少触发 1 次")

	entry.Reset(0)
	if entry.IsRunning() {
		t.Fatal("Reset(0) 后任务应停止")
	}

	time.Sleep(20 * time.Millisecond)
	stopped := count.Load()
	time.Sleep(60 * time.Millisecond)
	if got := count.Load(); got != stopped {
		t.Fatalf("Reset(0) 后任务仍在触发：%d -> %d", stopped, got)
	}
}

func TestResetFromCallback(t *testing.T) {
	var count atomic.Int64
	var entryPtr atomic.Pointer[Entry]
	ready := make(chan struct{})

	entry := Add(testInterval, func() {
		<-ready
		if count.Add(1) == 1 {
			entryPtr.Load().Reset(20 * time.Millisecond)
		}
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	entryPtr.Store(entry)
	close(ready)
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() >= 3
	}, "在回调内调用 Reset() 不应阻塞后续触发")
}

func TestStopFromCallback(t *testing.T) {
	var count atomic.Int64
	var entryPtr atomic.Pointer[Entry]
	ready := make(chan struct{})

	entry := Add(testInterval, func() {
		<-ready
		count.Add(1)
		entryPtr.Load().Stop()
	})
	if entry == nil {
		t.Fatal("Add() 返回了 nil")
	}
	entryPtr.Store(entry)
	close(ready)
	defer entry.Stop()

	waitFor(t, func() bool {
		return count.Load() >= 1
	}, "任务至少触发 1 次")

	time.Sleep(60 * time.Millisecond)
	if got := count.Load(); got != 1 {
		t.Fatalf("在回调内 Stop() 后触发次数 = %d, want 1", got)
	}
	if entry.IsRunning() {
		t.Fatal("在回调内 Stop() 后任务不应处于运行状态")
	}
}

func TestNilEntry(t *testing.T) {
	var entry *Entry
	entry.Stop()
	entry.Reset(10 * time.Millisecond)
	if entry.IsRunning() {
		t.Fatal("nil Entry 的 IsRunning() 应返回 false")
	}
}
