package rpool

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func waitUntil(t *testing.T, timeout time.Duration, condition func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("等待超时：%s", message)
}

func TestNewAndCap(t *testing.T) {
	pool := New(3)
	defer pool.Close()

	if got := pool.Cap(); got != 3 {
		t.Fatalf("Cap() = %d, want 3", got)
	}
	if pool.IsClosed() {
		t.Fatal("新建的协程池不应处于关闭状态")
	}
	if pool.IsPaused() {
		t.Fatal("新建的协程池不应处于暂停状态")
	}

	if old := pool.SetCap(5); old != 3 {
		t.Fatalf("SetCap(5) 返回旧值 %d, want 3", old)
	}
	if got := pool.Cap(); got != 5 {
		t.Fatalf("SetCap(5) 后 Cap() = %d, want 5", got)
	}
	if old := pool.SetCap(0); old != 5 {
		t.Fatalf("SetCap(0) 返回旧值 %d, want 5", old)
	}
	if got := pool.Cap(); got != -1 {
		t.Fatalf("SetCap(0) 后 Cap() = %d, want -1", got)
	}
}

func TestBasic(t *testing.T) {
	pool := New(5)
	defer pool.Close()

	var done atomic.Int64
	for i := 0; i < 100; i++ {
		if err := pool.Add(context.Background(), func(ctx context.Context) {
			done.Add(1)
		}); err != nil {
			t.Fatalf("Add() 返回错误：%v", err)
		}
	}

	waitUntil(t, 5*time.Second, func() bool {
		return done.Load() == 100
	}, "100 个任务应全部执行")
	waitUntil(t, 3*time.Second, func() bool {
		return pool.Size() == 0
	}, "任务执行完后协程数应回到 0")
	if got := pool.Jobs(); got != 0 {
		t.Fatalf("Jobs() = %d, want 0", got)
	}
}

func TestLimitConcurrency(t *testing.T) {
	pool := New(2)
	defer pool.Close()

	var (
		running    atomic.Int64
		maxRunning atomic.Int64
		done       atomic.Int64
	)
	for i := 0; i < 10; i++ {
		if err := pool.Add(context.Background(), func(ctx context.Context) {
			n := running.Add(1)
			for {
				current := maxRunning.Load()
				if n <= current || maxRunning.CompareAndSwap(current, n) {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
			running.Add(-1)
			done.Add(1)
		}); err != nil {
			t.Fatalf("Add() 返回错误：%v", err)
		}
	}

	waitUntil(t, 5*time.Second, func() bool {
		return done.Load() == 10
	}, "10 个任务应全部执行")
	if got := maxRunning.Load(); got > 2 {
		t.Fatalf("最大并发数 = %d, want 不超过 2", got)
	}
}

func TestPauseAndResume(t *testing.T) {
	pool := New(2)
	defer pool.Close()

	if !pool.Pause() {
		t.Fatal("Pause() 应返回 true")
	}
	if !pool.IsPaused() {
		t.Fatal("Pause() 后 IsPaused() 应为 true")
	}

	var done atomic.Int64
	if err := pool.Add(context.Background(), func(ctx context.Context) {
		done.Add(1)
	}); err != nil {
		t.Fatalf("暂停期间 Add() 返回错误：%v", err)
	}
	if got := pool.Jobs(); got != 1 {
		t.Fatalf("暂停期间 Jobs() = %d, want 1", got)
	}
	time.Sleep(150 * time.Millisecond)
	if got := done.Load(); got != 0 {
		t.Fatalf("暂停期间不应执行任务，实际执行了 %d 个", got)
	}

	if !pool.Resume() {
		t.Fatal("Resume() 应返回 true")
	}
	if pool.IsPaused() {
		t.Fatal("Resume() 后 IsPaused() 应为 false")
	}
	waitUntil(t, 5*time.Second, func() bool {
		return done.Load() == 1
	}, "恢复后任务应执行")
}

func TestAddWithRecover(t *testing.T) {
	pool := New(1)
	defer pool.Close()

	recovered := make(chan error, 1)
	if err := pool.AddWithRecover(
		context.Background(),
		func(ctx context.Context) { panic("boom") },
		func(ctx context.Context, exception error) { recovered <- exception },
	); err != nil {
		t.Fatalf("AddWithRecover() 返回错误：%v", err)
	}

	select {
	case err := <-recovered:
		if err == nil {
			t.Fatal("recoverFunc 收到 nil，want panic 错误")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("等待 recoverFunc 超时")
	}

	// panic 被恢复后，worker 应继续处理后续任务。
	var done atomic.Int64
	if err := pool.Add(context.Background(), func(ctx context.Context) {
		done.Add(1)
	}); err != nil {
		t.Fatalf("Add() 返回错误：%v", err)
	}
	waitUntil(t, 3*time.Second, func() bool {
		return done.Load() == 1
	}, "panic 恢复后协程池应继续工作")
}

func TestClearJobs(t *testing.T) {
	pool := New(1)
	defer pool.Close()
	pool.Pause()

	var done atomic.Int64
	for i := 0; i < 3; i++ {
		if err := pool.Add(context.Background(), func(ctx context.Context) {
			done.Add(1)
		}); err != nil {
			t.Fatalf("Add() 返回错误：%v", err)
		}
	}
	if got := pool.Jobs(); got != 3 {
		t.Fatalf("Jobs() = %d, want 3", got)
	}
	if got := pool.ClearJobs(); got != 3 {
		t.Fatalf("ClearJobs() = %d, want 3", got)
	}
	if got := pool.Jobs(); got != 0 {
		t.Fatalf("ClearJobs() 后 Jobs() = %d, want 0", got)
	}

	pool.Resume()
	time.Sleep(200 * time.Millisecond)
	if got := done.Load(); got != 0 {
		t.Fatalf("被清理的任务不应执行，实际执行了 %d 个", got)
	}
}

func TestClose(t *testing.T) {
	pool := New(1)
	pool.Close()

	if !pool.IsClosed() {
		t.Fatal("Close() 后 IsClosed() 应为 true")
	}
	if err := pool.Add(context.Background(), func(ctx context.Context) {}); err == nil {
		t.Fatal("关闭后 Add() 应返回错误")
	}
	pool.Close() // 重复关闭应安全
	if pool.Pause() {
		t.Fatal("关闭后 Pause() 应返回 false")
	}
	if pool.Resume() {
		t.Fatal("关闭后 Resume() 应返回 false")
	}
}

func TestShrinkAfterSetCap(t *testing.T) {
	pool := New(4)
	defer pool.Close()

	block := make(chan struct{})
	started := make(chan struct{}, 4)
	for i := 0; i < 4; i++ {
		if err := pool.Add(context.Background(), func(ctx context.Context) {
			started <- struct{}{}
			<-block
		}); err != nil {
			t.Fatalf("Add() 返回错误：%v", err)
		}
	}
	for i := 0; i < 4; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			t.Fatal("等待 worker 启动超时")
		}
	}

	pool.SetCap(1)
	close(block)
	waitUntil(t, 5*time.Second, func() bool {
		return pool.Size() <= 1
	}, "调小容量后协程数应逐步收缩到 1")
}

func TestLimitChanger(t *testing.T) {
	pool := NewWithOption(PoolOption{
		Limit: 1,
		LimitChanger: func(ctx context.Context, value *atomic.Int64) bool {
			if value.Load() < 2 {
				value.Store(2)
				return true
			}
			return false
		},
	})
	defer pool.Close()

	waitUntil(t, 5*time.Second, func() bool {
		return pool.Cap() == 2
	}, "LimitChanger 应把容量调整为 2")

	var done atomic.Int64
	for i := 0; i < 4; i++ {
		if err := pool.Add(context.Background(), func(ctx context.Context) {
			time.Sleep(10 * time.Millisecond)
			done.Add(1)
		}); err != nil {
			t.Fatalf("Add() 返回错误：%v", err)
		}
	}
	waitUntil(t, 5*time.Second, func() bool {
		return done.Load() == 4
	}, "调整容量后任务应全部执行")
}
