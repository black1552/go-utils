package cron

import (
	"sync"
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

func TestNew(t *testing.T) {
	scheduler := New()
	if scheduler == nil {
		t.Fatal("New() 返回了 nil")
	}
	if scheduler.IsRunning() {
		t.Fatal("新建的调度器不应处于运行状态")
	}
	if got := scheduler.Len(); got != 0 {
		t.Fatalf("新建的调度器任务数 = %d, want 0", got)
	}
	if err := scheduler.Stop(); err != nil {
		t.Fatalf("未启动时 Stop() 返回错误: %v", err)
	}
	if scheduler.IsRunning() {
		t.Fatal("Stop() 后调度器不应处于运行状态")
	}
}

func TestAddPeriodicJob(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	id := scheduler.Add(testInterval, func() {
		count.Add(1)
	})
	if id == 0 {
		t.Fatal("Add() 返回了 0，want 非 0 的任务 ID")
	}
	if scheduler.IsRunning() {
		t.Fatal("未调用 Start 前调度器不应处于运行状态")
	}
	if got := scheduler.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}
	if !scheduler.IsRunning() {
		t.Fatal("Start() 后调度器应处于运行状态")
	}
	if err := scheduler.Start(); err != ErrAlreadyRunning {
		t.Fatalf("重复 Start() 错误 = %v, want %v", err, ErrAlreadyRunning)
	}

	waitFor(t, func() bool {
		return count.Load() >= 3
	}, "周期任务至少触发 3 次")

	if err := scheduler.Stop(); err != nil {
		t.Fatalf("Stop() 返回错误: %v", err)
	}
	if scheduler.IsRunning() {
		t.Fatal("Stop() 后调度器不应处于运行状态")
	}
	if got := scheduler.Len(); got != 1 {
		t.Fatalf("Stop() 后周期任务应保留，Len() = %d, want 1", got)
	}

	stopped := count.Load()
	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != stopped {
		t.Fatalf("Stop() 后任务仍在触发：%d -> %d", stopped, got)
	}
}

func TestAddAfterStart(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}

	var count atomic.Int64
	id := scheduler.Add(testInterval, func() {
		count.Add(1)
	})
	if id == 0 {
		t.Fatal("运行中添加任务失败")
	}
	waitFor(t, func() bool {
		return count.Load() >= 2
	}, "运行中添加的任务应开始触发")
}

func TestAddInvalid(t *testing.T) {
	scheduler := New()
	job := func() {}

	cases := []struct {
		name string
		id   int
	}{
		{"间隔为 0", scheduler.Add(0, job)},
		{"间隔为负数", scheduler.Add(-time.Millisecond, job)},
		{"周期任务回调为 nil", scheduler.Add(testInterval, nil)},
		{"延迟为 0", scheduler.AddOnce(0, job)},
		{"延迟为负数", scheduler.AddOnce(-time.Millisecond, job)},
		{"一次性任务回调为 nil", scheduler.AddOnce(testInterval, nil)},
	}
	for _, c := range cases {
		if c.id != 0 {
			t.Errorf("%s: Add 返回 %d, want 0", c.name, c.id)
		}
	}
	if got := scheduler.Len(); got != 0 {
		t.Fatalf("无效任务不应注册，Len() = %d", got)
	}
}

func TestAddOnce(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}

	var count atomic.Int64
	id := scheduler.AddOnce(20*time.Millisecond, func() {
		count.Add(1)
	})
	if id == 0 {
		t.Fatal("AddOnce() 返回了 0，want 非 0 的任务 ID")
	}

	waitFor(t, func() bool {
		return count.Load() >= 1
	}, "一次性任务应在延迟后触发")
	waitFor(t, func() bool {
		return scheduler.Len() == 0
	}, "一次性任务触发后应自动移除")

	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != 1 {
		t.Fatalf("一次性任务触发次数 = %d, want 1", got)
	}
	if scheduler.Remove(id) {
		t.Fatal("一次性任务触发后不应还能被移除")
	}
}

func TestAddOnceBeforeStart(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	if id := scheduler.AddOnce(20*time.Millisecond, func() {
		count.Add(1)
	}); id == 0 {
		t.Fatal("AddOnce() 返回了 0，want 非 0 的任务 ID")
	}

	time.Sleep(30 * time.Millisecond)
	if got := count.Load(); got != 0 {
		t.Fatalf("未 Start 前一次性任务不应触发，触发次数 = %d", got)
	}

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}
	waitFor(t, func() bool {
		return count.Load() == 1
	}, "Start() 后一次性任务应触发一次")

	time.Sleep(50 * time.Millisecond)
	if got := count.Load(); got != 1 {
		t.Fatalf("一次性任务触发次数 = %d, want 1", got)
	}
}

func TestRemove(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}

	var count atomic.Int64
	id := scheduler.Add(testInterval, func() {
		count.Add(1)
	})
	waitFor(t, func() bool {
		return count.Load() >= 2
	}, "周期任务至少触发 2 次")

	if !scheduler.Remove(id) {
		t.Fatal("Remove() = false, want true")
	}
	if scheduler.Remove(id) {
		t.Fatal("重复 Remove() = true, want false")
	}
	if got := scheduler.Len(); got != 0 {
		t.Fatalf("Remove() 后 Len() = %d, want 0", got)
	}

	// 等待可能已经开始执行的回调结束，再确认没有新的触发。
	time.Sleep(30 * time.Millisecond)
	stopped := count.Load()
	time.Sleep(80 * time.Millisecond)
	if got := count.Load(); got != stopped {
		t.Fatalf("Remove() 后任务仍在触发：%d -> %d", stopped, got)
	}
}

func TestRemoveBeforeStart(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	id := scheduler.Add(testInterval, func() {
		count.Add(1)
	})
	if !scheduler.Remove(id) {
		t.Fatal("Remove() = false, want true")
	}
	if got := scheduler.Len(); got != 0 {
		t.Fatalf("Remove() 后 Len() = %d, want 0", got)
	}

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}
	time.Sleep(40 * time.Millisecond)
	if got := count.Load(); got != 0 {
		t.Fatalf("已移除的任务不应触发，触发次数 = %d", got)
	}
}

func TestRestart(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var count atomic.Int64
	scheduler.Add(testInterval, func() {
		count.Add(1)
	})
	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}
	waitFor(t, func() bool {
		return count.Load() >= 2
	}, "周期任务至少触发 2 次")

	if err := scheduler.Stop(); err != nil {
		t.Fatalf("Stop() 返回错误: %v", err)
	}
	stopped := count.Load()
	time.Sleep(20 * time.Millisecond)
	if got := count.Load(); got != stopped {
		t.Fatalf("Stop() 后任务仍在触发：%d -> %d", stopped, got)
	}

	if err := scheduler.Start(); err != nil {
		t.Fatalf("重新 Start() 返回错误: %v", err)
	}
	waitFor(t, func() bool {
		return count.Load() >= stopped+2
	}, "重新 Start() 后周期任务应恢复运行")
}

func TestPanicRecovery(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	var panics atomic.Int64
	var others atomic.Int64
	scheduler.Add(testInterval, func() {
		panics.Add(1)
		panic("测试用的 panic")
	})
	scheduler.Add(testInterval, func() {
		others.Add(1)
	})

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}
	waitFor(t, func() bool {
		return panics.Load() >= 3
	}, "发生 panic 的任务仍应持续触发")
	waitFor(t, func() bool {
		return others.Load() >= 3
	}, "一个任务 panic 不应影响其它任务")
}

func TestConcurrentAddRemove(t *testing.T) {
	scheduler := New()
	defer scheduler.Stop()

	if err := scheduler.Start(); err != nil {
		t.Fatalf("Start() 返回错误: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				id := scheduler.Add(testInterval, func() {})
				if id == 0 {
					t.Error("并发 Add() 返回了 0")
					continue
				}
				if !scheduler.Remove(id) {
					t.Error("并发 Remove() 返回了 false")
				}
			}
		}()
	}
	wg.Wait()

	if got := scheduler.Len(); got != 0 {
		t.Fatalf("并发添加并移除后 Len() = %d, want 0", got)
	}
}
