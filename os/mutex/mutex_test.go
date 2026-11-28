package mutex

import (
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

func TestLockUnlock(t *testing.T) {
	const name = "test:mutex:lock-unlock"

	Lock(name)
	if TryLock(name) {
		Unlock(name)
		t.Fatal("写锁已持有时 TryLock 应失败")
	}
	Unlock(name)

	if !TryLock(name) {
		t.Fatal("写锁释放后 TryLock 应成功")
	}
	Unlock(name)

	// 另一 goroutine 在锁释放前应保持阻塞，释放后才能进入。
	Lock(name)
	acquired := make(chan struct{})
	go func() {
		Lock(name)
		close(acquired)
		Unlock(name)
	}()

	select {
	case <-acquired:
		Unlock(name)
		t.Fatal("写锁未释放时其它 goroutine 不应获取成功")
	case <-time.After(100 * time.Millisecond):
	}

	Unlock(name)
	waitSignal(t, acquired, "写锁释放后其它 goroutine 未获取成功")
}

func TestTryLock(t *testing.T) {
	const name = "test:mutex:try-lock"

	if !TryLock(name) {
		t.Fatal("TryLock 首次获取写锁应成功")
	}
	if TryLock(name) {
		Unlock(name)
		t.Fatal("写锁已持有时 TryLock 应失败")
	}
	Unlock(name)

	if !TryLock(name) {
		t.Fatal("写锁释放后 TryLock 应重新成功")
	}
	Unlock(name)
}

func TestRLockRUnlock(t *testing.T) {
	const name = "test:mutex:rlock-runlock"

	RLock(name)
	RLock(name)

	if TryLock(name) {
		Unlock(name)
		t.Fatal("读锁持有期间不应获取到写锁")
	}

	// 释放其中一把读锁后仍有读锁持有，写锁仍应失败。
	RUnlock(name)
	if TryLock(name) {
		Unlock(name)
		t.Fatal("仍有读锁持有时不应获取到写锁")
	}

	RUnlock(name)
	if !TryLock(name) {
		t.Fatal("读锁全部释放后 TryLock 写锁应成功")
	}
	Unlock(name)
}

func TestUnlockWithoutLock(t *testing.T) {
	const writeName = "test:mutex:unlock-without-lock"
	const readName = "test:mutex:runlock-without-lock"

	defer func() {
		if reason := recover(); reason != nil {
			t.Fatalf("未加锁时 Unlock/RUnlock 不应 panic: %v", reason)
		}
	}()

	Unlock(writeName)
	RUnlock(readName)
}
