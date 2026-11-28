package mlock

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testTimeout = 2 * time.Second

// waitSignal 等待 ch 上的信号，超时则终止当前测试。
func waitSignal(t *testing.T, ch <-chan struct{}, message string) {
	t.Helper()

	select {
	case <-ch:
	case <-time.After(testTimeout):
		t.Fatal(message)
	}
}

func TestLockerLockSerializes(t *testing.T) {
	locker := New()
	const workers = 8

	entered := make(chan struct{}, workers)
	release := make(chan struct{})
	done := make(chan struct{}, workers)
	var active atomic.Int32
	var peak atomic.Int32
	var releaseOnce sync.Once
	releaseAll := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}
	defer releaseAll()

	for i := 0; i < workers; i++ {
		go func() {
			locker.Lock("shared")
			current := active.Add(1)
			if current > peak.Load() {
				peak.Store(current)
			}
			entered <- struct{}{}
			<-release
			active.Add(-1)
			locker.Unlock("shared")
			done <- struct{}{}
		}()
	}

	waitSignal(t, entered, "等待首个 goroutine 获取写锁超时")

	select {
	case <-entered:
		t.Fatal("写锁未释放时不应有第二个 goroutine 进入临界区")
	case <-time.After(100 * time.Millisecond):
	}

	releaseAll()
	for i := 1; i < workers; i++ {
		waitSignal(t, entered, "释放写锁后其它 goroutine 未依次进入临界区")
	}
	for i := 0; i < workers; i++ {
		waitSignal(t, done, "等待 goroutine 结束超时")
	}

	if got := peak.Load(); got != 1 {
		t.Fatalf("同时进入临界区的 goroutine 数 = %d, want 1", got)
	}
}

func TestLockerTryLock(t *testing.T) {
	locker := New()

	if !locker.TryLock("try") {
		t.Fatal("TryLock 首次获取写锁应成功")
	}
	if locker.TryLock("try") {
		locker.Unlock("try")
		t.Fatal("写锁已持有时 TryLock 应失败")
	}
	locker.Unlock("try")

	if !locker.TryLock("try") {
		t.Fatal("写锁释放后 TryLock 应重新成功")
	}
	locker.Unlock("try")

	locker.RLock("try-read")
	if locker.TryLock("try-read") {
		locker.Unlock("try-read")
		t.Fatal("读锁持有期间 TryLock 写锁应失败")
	}
	locker.RUnlock("try-read")

	if !locker.TryLock("try-read") {
		t.Fatal("读锁释放后 TryLock 写锁应成功")
	}
	locker.Unlock("try-read")
}

func TestLockerUnlockMissingKey(t *testing.T) {
	locker := New()

	// 对不存在的 key 解锁应安全返回，且不应创建锁记录。
	locker.Unlock("missing")
	locker.RUnlock("missing")

	if locker.Remove("missing") {
		t.Fatal("解锁不存在的 key 后不应留下锁记录")
	}
}

func TestLockerRWLockConcurrentReaders(t *testing.T) {
	locker := New()
	const readers = 4

	entered := make(chan struct{}, readers)
	release := make(chan struct{})
	done := make(chan struct{}, readers)
	var releaseOnce sync.Once
	releaseAll := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}
	defer releaseAll()

	for i := 0; i < readers; i++ {
		go func() {
			locker.RLock("rw")
			entered <- struct{}{}
			<-release
			locker.RUnlock("rw")
			done <- struct{}{}
		}()
	}

	for i := 0; i < readers; i++ {
		waitSignal(t, entered, "读者未能并发获取读锁")
	}

	if locker.TryLock("rw") {
		locker.Unlock("rw")
		t.Fatal("读锁持有期间不应获取到写锁")
	}

	writerAcquired := make(chan struct{})
	go func() {
		locker.Lock("rw")
		close(writerAcquired)
		locker.Unlock("rw")
	}()

	select {
	case <-writerAcquired:
		t.Fatal("读者释放前写锁不应获取成功")
	case <-time.After(100 * time.Millisecond):
	}

	releaseAll()
	for i := 0; i < readers; i++ {
		waitSignal(t, done, "等待读者释放读锁超时")
	}
	waitSignal(t, writerAcquired, "读者全部释放后写锁未获取成功")
}

func TestLockerRemove(t *testing.T) {
	locker := New()

	if locker.Remove("missing") {
		t.Fatal("移除不存在的 key 应返回 false")
	}

	locker.Lock("removable")
	locker.Unlock("removable")

	if !locker.Remove("removable") {
		t.Fatal("移除已存在的 key 应返回 true")
	}
	if locker.Remove("removable") {
		t.Fatal("重复移除同一个 key 应返回 false")
	}

	// 移除后再次使用同名 key 时应重新惰性创建锁。
	locker.Lock("removable")
	locker.Unlock("removable")
}

func TestLockerManagersAreIndependent(t *testing.T) {
	first := New()
	second := New()

	first.Lock("shared")
	if !second.TryLock("shared") {
		first.Unlock("shared")
		t.Fatal("不同 Locker 实例之间的同名锁不应互相阻塞")
	}
	second.Unlock("shared")
	first.Unlock("shared")
}
