package fsnotify

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// waitEvent 在 2 秒内等待指定路径与操作的事件，其它事件会被忽略。
func waitEvent(t *testing.T, events <-chan Event, op, path string) Event {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case ev := <-events:
			if ev.Op == op && filepath.Clean(ev.Path) == filepath.Clean(path) {
				return ev
			}
		case <-timer.C:
			t.Fatalf("等待事件 %s %s 超时", op, path)
			return Event{}
		}
	}
}

// expectNoEvent 在一段时间内断言没有事件到达。
func expectNoEvent(t *testing.T, events <-chan Event, d time.Duration) {
	t.Helper()
	select {
	case ev := <-events:
		t.Fatalf("不应再收到事件，但收到 %+v", ev)
	case <-time.After(d):
	}
}

// drainEvents 取走通道中已缓冲的事件。
func drainEvents(events <-chan Event) {
	for {
		select {
		case <-events:
		default:
			return
		}
	}
}

func TestNewDefaultInterval(t *testing.T) {
	w := New(0)
	defer w.Stop()
	if w.interval != 200*time.Millisecond {
		t.Fatalf("New(0) 的轮询间隔 = %v，期望 200ms", w.interval)
	}

	w = New(-time.Second)
	defer w.Stop()
	if w.interval != 200*time.Millisecond {
		t.Fatalf("New(-1s) 的轮询间隔 = %v，期望 200ms", w.interval)
	}

	w = New(30 * time.Millisecond)
	defer w.Stop()
	if w.interval != 30*time.Millisecond {
		t.Fatalf("New(30ms) 的轮询间隔 = %v，期望 30ms", w.interval)
	}
}

func TestAddMissingPath(t *testing.T) {
	w := New(0)
	defer w.Stop()

	err := w.Add(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("Add 缺失路径应当返回错误")
	}
	if !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("Add 错误信息应为中文并包含“不存在”，实际为 %q", err)
	}

	if err = w.Add(""); err == nil {
		t.Fatal("Add 空路径应当返回错误")
	}

	// 未监听的路径调用 Remove 应当被忽略。
	w.Remove("never-added")
}

func TestWriteEventForFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "watched.txt")
	if err := os.WriteFile(file, []byte("v1"), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}

	w := New(30 * time.Millisecond)
	defer w.Stop()
	if err := w.Add(file); err != nil {
		t.Fatalf("Add 文件失败: %v", err)
	}
	w.Start()

	if err := os.WriteFile(file, []byte("v2-changed"), 0o644); err != nil {
		t.Fatalf("修改测试文件失败: %v", err)
	}

	ev := waitEvent(t, w.Events(), OpWrite, file)
	if ev.Op != OpWrite || filepath.Clean(ev.Path) != file {
		t.Fatalf("write 事件 = %+v，期望 Path=%q Op=%q", ev, file, OpWrite)
	}
}

func TestCreateWriteRemoveEventsInDir(t *testing.T) {
	dir := t.TempDir()
	w := New(30 * time.Millisecond)
	defer w.Stop()
	if err := w.Add(dir); err != nil {
		t.Fatalf("Add 目录失败: %v", err)
	}
	w.Start()

	file := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}
	waitEvent(t, w.Events(), OpCreate, file)

	if err := os.WriteFile(file, []byte("hello world"), 0o644); err != nil {
		t.Fatalf("修改测试文件失败: %v", err)
	}
	waitEvent(t, w.Events(), OpWrite, file)

	if err := os.Remove(file); err != nil {
		t.Fatalf("删除测试文件失败: %v", err)
	}
	waitEvent(t, w.Events(), OpRemove, file)
}

func TestRemoveStopsWatchingPath(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "removed-target.txt")
	if err := os.WriteFile(file, []byte("v1"), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}

	w := New(30 * time.Millisecond)
	defer w.Stop()
	if err := w.Add(file); err != nil {
		t.Fatalf("Add 文件失败: %v", err)
	}
	w.Start()
	w.Remove(file)

	if err := os.WriteFile(file, []byte("v2-changed"), 0o644); err != nil {
		t.Fatalf("修改测试文件失败: %v", err)
	}
	expectNoEvent(t, w.Events(), 150*time.Millisecond)
}

func TestStopIdempotentAndNoEventsAfterStop(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "stop.txt")
	if err := os.WriteFile(file, []byte("one"), 0o644); err != nil {
		t.Fatalf("准备测试文件失败: %v", err)
	}

	w := New(30 * time.Millisecond)
	if err := w.Add(file); err != nil {
		t.Fatalf("Add 文件失败: %v", err)
	}
	w.Start()

	if err := os.WriteFile(file, []byte("two-longer"), 0o644); err != nil {
		t.Fatalf("修改测试文件失败: %v", err)
	}
	waitEvent(t, w.Events(), OpWrite, file)

	w.Stop()
	w.Stop() // 幂等，不应 panic 或阻塞

	// Stop 前可能已有事件进入缓冲，先清空再验证停止后不再推送。
	drainEvents(w.Events())

	if err := os.WriteFile(file, []byte("three-longer-still"), 0o644); err != nil {
		t.Fatalf("修改测试文件失败: %v", err)
	}
	expectNoEvent(t, w.Events(), 150*time.Millisecond)

	// 停止后 Start 不应重新启动，Add 应返回错误。
	w.Start()
	if err := w.Add(file); err == nil || !strings.Contains(err.Error(), "已停止") {
		t.Fatalf("停止后 Add 错误 = %v，期望包含“已停止”", err)
	}
}

func TestStopBeforeStart(t *testing.T) {
	w := New(30 * time.Millisecond)
	w.Stop() // 未 Start 时 Stop 不应阻塞
	w.Start()

	expectNoEvent(t, w.Events(), 100*time.Millisecond)
}
