package ctx

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestNew(t *testing.T) {
	ctx := New()
	if ctx == nil {
		t.Fatal("New() 返回了 nil")
	}
	if got := Get(ctx, "missing"); got != nil {
		t.Fatalf("New() 的上下文应为空，Get() = %v", got)
	}
}

func TestSetGet(t *testing.T) {
	ctx := New()
	ctx = Set(ctx, "name", "张三")
	ctx = Set(ctx, "age", 18)
	ctx = Set(ctx, "enabled", true)

	if got := Get(ctx, "name"); got != "张三" {
		t.Fatalf("Get(name) = %v, want 张三", got)
	}
	if got := Get(ctx, "age"); got != 18 {
		t.Fatalf("Get(age) = %v, want 18", got)
	}
	if got := Get(ctx, "enabled"); got != true {
		t.Fatalf("Get(enabled) = %v, want true", got)
	}
	if got := Get(ctx, "missing"); got != nil {
		t.Fatalf("Get(missing) = %v, want nil", got)
	}
}

func TestSetOverwrite(t *testing.T) {
	parent := Set(New(), "name", "张三")
	child := Set(parent, "name", "李四")

	if got := Get(child, "name"); got != "李四" {
		t.Fatalf("子上下文 Get(name) = %v, want 李四", got)
	}
	if got := Get(parent, "name"); got != "张三" {
		t.Fatalf("父上下文不应被修改，Get(name) = %v, want 张三", got)
	}
}

func TestGetString(t *testing.T) {
	ctx := New()
	ctx = Set(ctx, "string", "hello")
	ctx = Set(ctx, "int", 123)
	ctx = Set(ctx, "nil", nil)

	cases := []struct {
		key  string
		want string
	}{
		{"string", "hello"},
		{"int", "123"},
		{"nil", ""},
		{"missing", ""},
	}
	for _, c := range cases {
		if got := GetString(ctx, c.key); got != c.want {
			t.Errorf("GetString(%s) = %q, want %q", c.key, got, c.want)
		}
	}
}

func TestGetInt(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  int
	}{
		{"int", 10, 10},
		{"int64", int64(20), 20},
		{"uint", uint(30), 30},
		{"float64", 40.9, 40},
		{"string", "50", 50},
		{"string with spaces", " 60 ", 60},
		{"bool true", true, 1},
		{"bool false", false, 0},
		{"invalid string", "abc", 0},
		{"nil", nil, 0},
	}
	for _, c := range cases {
		ctx := Set(New(), "value", c.value)
		if got := GetInt(ctx, "value"); got != c.want {
			t.Errorf("%s: GetInt() = %d, want %d", c.name, got, c.want)
		}
	}
	if got := GetInt(New(), "missing"); got != 0 {
		t.Errorf("缺失键 GetInt() = %d, want 0", got)
	}
}

func TestRemove(t *testing.T) {
	ctx := Set(New(), "name", "张三")
	ctx = Set(ctx, "age", 18)
	removed := Remove(ctx, "name")

	if got := Get(removed, "name"); got != nil {
		t.Fatalf("Remove 后 Get(name) = %v, want nil", got)
	}
	if got := Get(removed, "age"); got != 18 {
		t.Fatalf("Remove 不应影响其它键，Get(age) = %v, want 18", got)
	}
	if got := Get(ctx, "name"); got != "张三" {
		t.Fatalf("Remove 不应修改原上下文，Get(name) = %v, want 张三", got)
	}

	// 删除不存在的键不应 panic，也不应影响已有键。
	removed = Remove(removed, "missing")
	if got := Get(removed, "age"); got != 18 {
		t.Fatalf("删除不存在的键后 Get(age) = %v, want 18", got)
	}
}

func TestNilContext(t *testing.T) {
	var ctx context.Context

	derived := Set(ctx, "name", "张三")
	if got := Get(derived, "name"); got != "张三" {
		t.Fatalf("Set(nil, ...) 后 Get(name) = %v, want 张三", got)
	}
	if got := Get(nil, "name"); got != nil {
		t.Fatalf("Get(nil, ...) = %v, want nil", got)
	}
	if got := GetString(nil, "name"); got != "" {
		t.Fatalf("GetString(nil, ...) = %q, want 空字符串", got)
	}
	if got := GetInt(nil, "name"); got != 0 {
		t.Fatalf("GetInt(nil, ...) = %d, want 0", got)
	}
	if got := Remove(nil, "name"); got == nil {
		t.Fatal("Remove(nil, ...) 不应返回 nil")
	}
}

func TestParentValueInheritance(t *testing.T) {
	parent := Set(New(), "parent", "p")
	parent = Set(parent, "shared", "parent-value")
	child := Set(parent, "child", "c")

	if got := Get(child, "parent"); got != "p" {
		t.Fatalf("派生上下文应继承父值，Get(parent) = %v, want p", got)
	}
	if got := Get(child, "shared"); got != "parent-value" {
		t.Fatalf("派生上下文应继承父值，Get(shared) = %v, want parent-value", got)
	}
	if got := Get(child, "child"); got != "c" {
		t.Fatalf("派生上下文 Get(child) = %v, want c", got)
	}
	if got := Get(parent, "child"); got != nil {
		t.Fatalf("父上下文不应看到派生上下文新增的键，Get(child) = %v, want nil", got)
	}
}

func TestConcurrentSetGet(t *testing.T) {
	base := Set(New(), "base", "value")
	const count = 100

	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", i)
			ctx := Set(base, key, i)
			if got := GetInt(ctx, key); got != i {
				t.Errorf("并发 GetInt(%s) = %d, want %d", key, got, i)
			}
			if got := Get(ctx, "base"); got != "value" {
				t.Errorf("并发上下文未继承父值，Get(base) = %v", got)
			}
			if got := Get(base, key); got != nil {
				t.Errorf("父上下文被并发修改，Get(%s) = %v", key, got)
			}
		}(i)
	}
	wg.Wait()
}
