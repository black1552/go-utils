package utils

import (
	"sort"
	"testing"
	"time"
)

// TestCacheSetGet 测试 Set/Get 以及基于 TTL 的惰性过期。
func TestCacheSetGet(t *testing.T) {
	c := NewCache()

	c.Set("key", "value", 50*time.Millisecond)
	if value, ok := c.Get("key"); !ok || value != "value" {
		t.Fatalf("Get = (%v, %v)，期望 (\"value\", true)", value, ok)
	}

	time.Sleep(80 * time.Millisecond)
	if value, ok := c.Get("key"); ok || value != nil {
		t.Errorf("过期后 Get = (%v, %v)，期望 (nil, false)", value, ok)
	}
	if c.Contains("key") {
		t.Error("过期后 Contains 应返回 false")
	}
	if n := c.Size(); n != 0 {
		t.Errorf("过期后 Size = %d，期望 0", n)
	}

	// 覆盖写入应更新值与过期时间。
	c.Set("key", 1, time.Minute)
	c.Set("key", 2, time.Minute)
	if value, ok := c.Get("key"); !ok || value != 2 {
		t.Errorf("覆盖写入后 Get = (%v, %v)，期望 (2, true)", value, ok)
	}

	// 未提供 TTL 时默认永不过期。
	c.Set("forever", true)
	time.Sleep(10 * time.Millisecond)
	if value, ok := c.Get("forever"); !ok || value != true {
		t.Errorf("默认 TTL 缓存项 Get = (%v, %v)，期望 (true, true)", value, ok)
	}
	if remaining, ok := c.TTL("forever"); !ok || remaining != 0 {
		t.Errorf("永不过期项 TTL = (%v, %v)，期望 (0, true)", remaining, ok)
	}
}

// TestCacheDefaultTTL 测试构造时指定的默认 TTL 对 Set/SetIfNotExist/GetOrSet 生效。
func TestCacheDefaultTTL(t *testing.T) {
	c := NewCache(50 * time.Millisecond)

	c.Set("a", "a")
	if remaining, ok := c.TTL("a"); !ok || remaining <= 0 || remaining > 50*time.Millisecond {
		t.Fatalf("默认 TTL 项 TTL = (%v, %v)，期望大于 0 且不超过 50ms", remaining, ok)
	}

	if !c.SetIfNotExist("b", "b") {
		t.Error("SetIfNotExist 首次写入应返回 true")
	}
	if value := c.GetOrSet("d", "d"); value != "d" {
		t.Errorf("GetOrSet 首次返回值 = %v，期望 \"d\"", value)
	}

	time.Sleep(80 * time.Millisecond)
	for _, key := range []string{"a", "b", "d"} {
		if _, ok := c.Get(key); ok {
			t.Errorf("默认 TTL 过期后 Get(%q) 仍存在", key)
		}
	}

	// 零值 Cache 也可直接使用，defaultTTL 为 0 表示永不过期。
	var zero Cache
	zero.Set("zero", "ok")
	if value, ok := zero.Get("zero"); !ok || value != "ok" {
		t.Errorf("零值 Cache Get = (%v, %v)，期望 (\"ok\", true)", value, ok)
	}
	if remaining, ok := zero.TTL("zero"); !ok || remaining != 0 {
		t.Errorf("零值 Cache TTL = (%v, %v)，期望 (0, true)", remaining, ok)
	}
}

// TestCacheSetIfNotExist 测试 SetIfNotExist 仅在键不存在或已过期时写入。
func TestCacheSetIfNotExist(t *testing.T) {
	c := NewCache()

	if !c.SetIfNotExist("key", 1, time.Minute) {
		t.Error("首次 SetIfNotExist 应返回 true")
	}
	if c.SetIfNotExist("key", 2, time.Minute) {
		t.Error("键已存在时 SetIfNotExist 应返回 false")
	}
	if value, ok := c.Get("key"); !ok || value != 1 {
		t.Errorf("已存在键的值被覆盖: Get = (%v, %v)，期望 (1, true)", value, ok)
	}

	// 过期后视为不存在，可以重新写入。
	c.SetIfNotExist("short", "old", 50*time.Millisecond)
	time.Sleep(80 * time.Millisecond)
	if !c.SetIfNotExist("short", "new", time.Minute) {
		t.Error("键过期后 SetIfNotExist 应返回 true")
	}
	if value, ok := c.Get("short"); !ok || value != "new" {
		t.Errorf("过期后重新写入的值 = (%v, %v)，期望 (\"new\", true)", value, ok)
	}
}

// TestCacheGetOrSet 测试 GetOrSet 的读取与写入语义。
func TestCacheGetOrSet(t *testing.T) {
	c := NewCache(50 * time.Millisecond)

	if value := c.GetOrSet("key", "first"); value != "first" {
		t.Errorf("首次 GetOrSet = %v，期望 \"first\"", value)
	}
	if value := c.GetOrSet("key", "second"); value != "first" {
		t.Errorf("已存在时 GetOrSet = %v，期望 \"first\"", value)
	}
	if value, ok := c.Get("key"); !ok || value != "first" {
		t.Errorf("Get = (%v, %v)，期望 (\"first\", true)", value, ok)
	}

	time.Sleep(80 * time.Millisecond)
	if value := c.GetOrSet("key", "second"); value != "second" {
		t.Errorf("过期后 GetOrSet = %v，期望 \"second\"", value)
	}
	if value, ok := c.Get("key"); !ok || value != "second" {
		t.Errorf("过期后重新写入的 Get = (%v, %v)，期望 (\"second\", true)", value, ok)
	}

	// 显式 TTL 优先于默认 TTL。
	c.GetOrSet("explicit", 1, 0)
	if remaining, ok := c.TTL("explicit"); !ok || remaining != 0 {
		t.Errorf("永不过期项 TTL = (%v, %v)，期望 (0, true)", remaining, ok)
	}
}

// TestCacheRemoveContains 测试 Remove 与 Contains。
func TestCacheRemoveContains(t *testing.T) {
	c := NewCache()

	c.Set("key", "value")
	if !c.Contains("key") {
		t.Error("Contains 应返回 true")
	}

	c.Remove("key")
	if c.Contains("key") {
		t.Error("Remove 后 Contains 应返回 false")
	}
	if _, ok := c.Get("key"); ok {
		t.Error("Remove 后 Get 应返回 false")
	}
	// 删除不存在的键不应 panic。
	c.Remove("not-exist")

	c.Set("expired", 1, 50*time.Millisecond)
	time.Sleep(80 * time.Millisecond)
	if c.Contains("expired") {
		t.Error("过期后 Contains 应返回 false")
	}
}

// TestCacheSizeKeys 测试 Size 与 Keys 只统计未过期项。
func TestCacheSizeKeys(t *testing.T) {
	c := NewCache()

	if n := c.Size(); n != 0 {
		t.Errorf("空缓存 Size = %d，期望 0", n)
	}
	if keys := c.Keys(); len(keys) != 0 {
		t.Errorf("空缓存 Keys = %v，期望空切片", keys)
	}

	c.Set("a", 1)
	c.Set("b", 2)
	c.Set("c", 3, 50*time.Millisecond)

	if n := c.Size(); n != 3 {
		t.Errorf("Size = %d，期望 3", n)
	}
	keys := c.Keys()
	sort.Strings(keys)
	if len(keys) != 3 || keys[0] != "a" || keys[1] != "b" || keys[2] != "c" {
		t.Errorf("Keys = %v，期望 [a b c]", keys)
	}

	time.Sleep(80 * time.Millisecond)
	if n := c.Size(); n != 2 {
		t.Errorf("过期后 Size = %d，期望 2", n)
	}
	keys = c.Keys()
	sort.Strings(keys)
	if len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Errorf("过期后 Keys = %v，期望 [a b]", keys)
	}

	// 返回的切片是副本，修改它不影响缓存。
	keys[0] = "modified"
	if !c.Contains("a") {
		t.Error("修改 Keys 返回的切片不应影响缓存")
	}
}

// TestCacheClear 测试 Clear 清空全部缓存项。
func TestCacheClear(t *testing.T) {
	c := NewCache()

	c.Set("a", 1)
	c.Set("b", 2)
	c.Clear()

	if n := c.Size(); n != 0 {
		t.Errorf("Clear 后 Size = %d，期望 0", n)
	}
	if keys := c.Keys(); len(keys) != 0 {
		t.Errorf("Clear 后 Keys = %v，期望空切片", keys)
	}
	if _, ok := c.Get("a"); ok {
		t.Error("Clear 后 Get 应返回 false")
	}

	// 清空后仍可正常写入。
	c.Set("c", 3)
	if value, ok := c.Get("c"); !ok || value != 3 {
		t.Errorf("Clear 后写入 Get = (%v, %v)，期望 (3, true)", value, ok)
	}
}

// TestCacheSetExpire 测试 SetExpire 修改过期时间。
func TestCacheSetExpire(t *testing.T) {
	c := NewCache()

	if c.SetExpire("not-exist", time.Minute) {
		t.Error("不存在的键 SetExpire 应返回 false")
	}

	c.Set("key", "value")
	if !c.SetExpire("key", 50*time.Millisecond) {
		t.Fatal("已存在的键 SetExpire 应返回 true")
	}
	if remaining, ok := c.TTL("key"); !ok || remaining <= 0 || remaining > 50*time.Millisecond {
		t.Errorf("SetExpire 后 TTL = (%v, %v)，期望大于 0 且不超过 50ms", remaining, ok)
	}

	time.Sleep(80 * time.Millisecond)
	if _, ok := c.Get("key"); ok {
		t.Error("SetExpire 设置的过期时间未生效")
	}
	if c.SetExpire("key", time.Minute) {
		t.Error("过期后的键 SetExpire 应返回 false")
	}

	// ttl <= 0 表示改为永不过期。
	c.Set("forever", 1, 50*time.Millisecond)
	if !c.SetExpire("forever", 0) {
		t.Fatal("SetExpire(0) 应返回 true")
	}
	if remaining, ok := c.TTL("forever"); !ok || remaining != 0 {
		t.Errorf("改为永不过期后 TTL = (%v, %v)，期望 (0, true)", remaining, ok)
	}
	time.Sleep(80 * time.Millisecond)
	if value, ok := c.Get("forever"); !ok || value != 1 {
		t.Errorf("改为永不过期后 Get = (%v, %v)，期望 (1, true)", value, ok)
	}
}

// TestCacheTTL 测试 TTL 的返回值与不存在键的处理。
func TestCacheTTL(t *testing.T) {
	c := NewCache(200 * time.Millisecond)

	c.Set("key", "value")
	remaining, ok := c.TTL("key")
	if !ok {
		t.Fatal("已存在的键 TTL 应返回 true")
	}
	if remaining <= 0 || remaining > 200*time.Millisecond {
		t.Errorf("TTL = %v，期望大于 0 且不超过 200ms", remaining)
	}

	if _, ok := c.TTL("not-exist"); ok {
		t.Error("不存在的键 TTL 应返回 false")
	}

	c.Set("forever", "value", 0)
	if remaining, ok := c.TTL("forever"); !ok || remaining != 0 {
		t.Errorf("永不过期键 TTL = (%v, %v)，期望 (0, true)", remaining, ok)
	}

	c.Set("short", "value", 50*time.Millisecond)
	time.Sleep(80 * time.Millisecond)
	if _, ok := c.TTL("short"); ok {
		t.Error("过期后的键 TTL 应返回 false")
	}
	if _, ok := c.Get("short"); ok {
		t.Error("TTL 检查过期后 Get 应返回 false")
	}
}
