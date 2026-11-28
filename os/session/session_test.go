package session

import (
	"encoding/hex"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestNewTimeout(t *testing.T) {
	if got := New().timeout; got != 30*time.Minute {
		t.Fatalf("New() 默认超时 = %v, want 30m", got)
	}
	if got := New(0).timeout; got != 30*time.Minute {
		t.Fatalf("New(0) 超时 = %v, want 30m", got)
	}
	if got := New(-time.Second).timeout; got != 30*time.Minute {
		t.Fatalf("New(-1s) 超时 = %v, want 30m", got)
	}
	if got := New(5 * time.Second).timeout; got != 5*time.Second {
		t.Fatalf("New(5s) 超时 = %v, want 5s", got)
	}
	if got := New(time.Second, time.Hour).timeout; got != time.Second {
		t.Fatalf("New(1s, 1h) 超时 = %v, want 1s", got)
	}
}

func TestCreateRandomID(t *testing.T) {
	manager := New()
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}
	if len(id) != randomIDBytes*2 {
		t.Fatalf("随机 ID 长度 = %d, want %d, id = %q", len(id), randomIDBytes*2, id)
	}
	if _, err := hex.DecodeString(id); err != nil {
		t.Fatalf("随机 ID 不是合法的十六进制字符串: %q, err = %v", id, err)
	}
	if !manager.Exists(id) {
		t.Fatal("Create() 后 Exists() = false, want true")
	}
	data, ok := manager.Get(id)
	if !ok {
		t.Fatal("Create() 后 Get() = false, want true")
	}
	if len(data) != 0 {
		t.Fatalf("新会话应为空, len(data) = %d", len(data))
	}
}

func TestCreateWithID(t *testing.T) {
	manager := New()
	id, err := manager.Create("user-1001")
	if err != nil {
		t.Fatalf("Create(id) 返回错误: %v", err)
	}
	if id != "user-1001" {
		t.Fatalf("Create(id) = %q, want user-1001", id)
	}
	if !manager.Exists(id) {
		t.Fatal("Create(id) 后 Exists() = false, want true")
	}
	if got := manager.Size(); got != 1 {
		t.Fatalf("Size() = %d, want 1", got)
	}
}

func TestCreateOverwritesSameID(t *testing.T) {
	manager := New()
	first, err := manager.Create("dup")
	if err != nil {
		t.Fatalf("Create(dup) 返回错误: %v", err)
	}
	if !manager.Set(first, "name", "张三") {
		t.Fatal("Set() = false, want true")
	}
	second, err := manager.Create("dup")
	if err != nil {
		t.Fatalf("再次 Create(dup) 返回错误: %v", err)
	}
	if second != first {
		t.Fatalf("同 ID 创建返回 %q, want %q", second, first)
	}
	data, ok := manager.Get(second)
	if !ok {
		t.Fatal("覆盖后 Get() = false, want true")
	}
	if _, exists := data["name"]; exists {
		t.Fatal("同 ID 覆盖后应得到新的空会话")
	}
	if got := manager.Size(); got != 1 {
		t.Fatalf("Size() = %d, want 1", got)
	}
}

func TestRandomIDUnique(t *testing.T) {
	manager := New()
	const count = 500

	ids := make(map[string]struct{}, count)
	for i := 0; i < count; i++ {
		id, err := manager.Create()
		if err != nil {
			t.Fatalf("第 %d 次 Create() 返回错误: %v", i, err)
		}
		if _, duplicated := ids[id]; duplicated {
			t.Fatalf("随机 ID 重复: %q", id)
		}
		ids[id] = struct{}{}
	}
	if len(ids) != count {
		t.Fatalf("唯一随机 ID 数量 = %d, want %d", len(ids), count)
	}
	if got := manager.Size(); got != count {
		t.Fatalf("Size() = %d, want %d", got, count)
	}
}

func TestSetGet(t *testing.T) {
	manager := New()
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}

	if ok := manager.Set(id, "name", "张三"); !ok {
		t.Fatal("Set(name) = false, want true")
	}
	if ok := manager.Set(id, "age", 18); !ok {
		t.Fatal("Set(age) = false, want true")
	}
	if ok := manager.Set(id, "name", "李四"); !ok {
		t.Fatal("覆盖 Set(name) = false, want true")
	}

	data, ok := manager.Get(id)
	if !ok {
		t.Fatal("Get() = false, want true")
	}
	if got := data["name"]; got != "李四" {
		t.Fatalf("data[name] = %v, want 李四", got)
	}
	if got := data["age"]; got != 18 {
		t.Fatalf("data[age] = %v, want 18", got)
	}
	if _, exists := data["missing"]; exists {
		t.Fatal("未设置的键不应存在")
	}
}

func TestGetSetMissing(t *testing.T) {
	manager := New()

	data, ok := manager.Get("missing")
	if ok || data != nil {
		t.Fatalf("缺失会话 Get() = (%v, %v), want (nil, false)", data, ok)
	}
	if ok := manager.Set("missing", "key", "value"); ok {
		t.Fatal("缺失会话 Set() = true, want false")
	}
	if manager.Exists("missing") {
		t.Fatal("缺失会话 Exists() = true, want false")
	}

	// 删除不存在的会话不应触发 panic。
	manager.Remove("missing")
	if got := manager.Size(); got != 0 {
		t.Fatalf("Size() = %d, want 0", got)
	}
}

func TestRemove(t *testing.T) {
	manager := New()
	id, err := manager.Create("removable")
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}
	if !manager.Set(id, "name", "张三") {
		t.Fatal("Set() = false, want true")
	}

	manager.Remove(id)

	if _, ok := manager.Get(id); ok {
		t.Fatal("Remove() 后 Get() = true, want false")
	}
	if manager.Exists(id) {
		t.Fatal("Remove() 后 Exists() = true, want false")
	}
	if got := manager.Size(); got != 0 {
		t.Fatalf("Remove() 后 Size() = %d, want 0", got)
	}
}

func TestExpire(t *testing.T) {
	manager := New(50 * time.Millisecond)
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}
	if !manager.Set(id, "name", "张三") {
		t.Fatal("Set() = false, want true")
	}

	time.Sleep(80 * time.Millisecond)

	if _, ok := manager.Get(id); ok {
		t.Fatal("过期后 Get() = true, want false")
	}
	if manager.Exists(id) {
		t.Fatal("过期后 Exists() = true, want false")
	}
	if ok := manager.Set(id, "name", "李四"); ok {
		t.Fatal("过期后 Set() = true, want false")
	}
	if got := manager.Size(); got != 0 {
		t.Fatalf("过期后 Size() = %d, want 0", got)
	}

	// 过期会话已被惰性删除，再次 Get 仍应失败。
	if _, ok := manager.Get(id); ok {
		t.Fatal("过期会话被清理后 Get() = true, want false")
	}
}

func TestSlidingExpire(t *testing.T) {
	manager := New(300 * time.Millisecond)
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}

	// 每次访问都远小于空闲时间，持续访问应让会话保持有效。
	for i := 0; i < 3; i++ {
		time.Sleep(50 * time.Millisecond)
		if _, ok := manager.Get(id); !ok {
			t.Fatalf("第 %d 次访问时会话已过期", i+1)
		}
	}

	// 停止访问超过空闲时间后会话应过期。
	time.Sleep(500 * time.Millisecond)
	if _, ok := manager.Get(id); ok {
		t.Fatal("停止访问超过空闲时间后 Get() = true, want false")
	}
}

func TestSizeAndClear(t *testing.T) {
	manager := New()
	for i := 0; i < 3; i++ {
		if _, err := manager.Create(fmt.Sprintf("session-%d", i)); err != nil {
			t.Fatalf("Create(session-%d) 返回错误: %v", i, err)
		}
	}
	if got := manager.Size(); got != 3 {
		t.Fatalf("Size() = %d, want 3", got)
	}

	manager.Clear()

	if got := manager.Size(); got != 0 {
		t.Fatalf("Clear() 后 Size() = %d, want 0", got)
	}
	if manager.Exists("session-0") {
		t.Fatal("Clear() 后 Exists(session-0) = true, want false")
	}

	// Clear 之后仍可继续创建会话。
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Clear() 后 Create() 返回错误: %v", err)
	}
	if !manager.Exists(id) {
		t.Fatal("Clear() 后新建会话 Exists() = false, want true")
	}
}

func TestSizeExcludesExpired(t *testing.T) {
	manager := New(50 * time.Millisecond)
	if _, err := manager.Create("short-lived"); err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}
	time.Sleep(80 * time.Millisecond)

	if got := manager.Size(); got != 0 {
		t.Fatalf("过期后 Size() = %d, want 0", got)
	}
}

func TestConcurrentAccess(t *testing.T) {
	manager := New()
	id, err := manager.Create()
	if err != nil {
		t.Fatalf("Create() 返回错误: %v", err)
	}

	const workers = 100
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", i)
			if !manager.Set(id, key, i) {
				t.Errorf("并发 Set(%s) = false, want true", key)
			}
			if !manager.Exists(id) {
				t.Errorf("并发 Exists() = false, want true")
			}
			if _, ok := manager.Get(id); !ok {
				t.Errorf("并发 Get() = false, want true")
			}
		}(i)
	}
	wg.Wait()

	if got := manager.Size(); got != 1 {
		t.Fatalf("并发访问后 Size() = %d, want 1", got)
	}
}
