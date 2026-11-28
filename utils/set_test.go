package utils

import (
	"strings"
	"sync"
	"testing"
)

// assertSetElements 断言集合中的元素恰好为 want 指定的集合。
func assertSetElements[T comparable](t *testing.T, name string, got *Set[T], want ...T) {
	t.Helper()
	wantMap := make(map[T]struct{}, len(want))
	for _, item := range want {
		wantMap[item] = struct{}{}
	}
	if got.Size() != len(wantMap) {
		t.Fatalf("%s: Size = %d，期望 %d（元素：%v）", name, got.Size(), len(wantMap), want)
	}
	for item := range wantMap {
		if !got.Contains(item) {
			t.Fatalf("%s: 缺少元素 %v", name, item)
		}
	}
	for _, item := range got.Slice() {
		if _, ok := wantMap[item]; !ok {
			t.Fatalf("%s: 出现多余元素 %v", name, item)
		}
	}
}

func TestSetEmpty(t *testing.T) {
	set := NewSet[int]()
	if set.Size() != 0 {
		t.Fatalf("空集合 Size = %d，期望 0", set.Size())
	}
	if set.Contains(1) {
		t.Fatal("空集合不应包含任何元素")
	}
	if got := set.Join(","); got != "" {
		t.Fatalf("空集合 Join = %q，期望空字符串", got)
	}
	if got := set.Slice(); got == nil || len(got) != 0 {
		t.Fatalf("空集合 Slice = %v，期望长度为 0 的非 nil 切片", got)
	}
	if got := set.Union(nil); got.Size() != 0 {
		t.Fatalf("空集合 Union(nil) 大小 = %d，期望 0", got.Size())
	}
	if got := set.Intersect(nil); got.Size() != 0 {
		t.Fatalf("空集合 Intersect(nil) 大小 = %d，期望 0", got.Size())
	}
	if got := set.Difference(nil); got.Size() != 0 {
		t.Fatalf("空集合 Difference(nil) 大小 = %d，期望 0", got.Size())
	}
	if got := set.Clone(); got.Size() != 0 {
		t.Fatalf("空集合 Clone 大小 = %d，期望 0", got.Size())
	}
	set.Range(func(item int) bool {
		t.Fatalf("空集合 Range 不应遍历到元素 %v", item)
		return false
	})
	set.Remove(1) // 删除不存在的元素不应 panic
	set.Clear()
	if set.Size() != 0 {
		t.Fatalf("空集合 Clear 后 Size = %d，期望 0", set.Size())
	}
}

func TestSetZeroValue(t *testing.T) {
	var set Set[string]
	if set.Size() != 0 {
		t.Fatalf("零值集合 Size = %d，期望 0", set.Size())
	}
	if set.Contains("a") {
		t.Fatal("零值集合不应包含任何元素")
	}
	set.Remove("a") // 零值集合删除元素不应 panic

	set.Add("a", "a", "b")
	assertSetElements(t, "零值集合 Add", &set, "a", "b")

	set.Remove("a")
	assertSetElements(t, "零值集合 Remove", &set, "b")

	set.Clear()
	if set.Size() != 0 {
		t.Fatalf("零值集合 Clear 后 Size = %d，期望 0", set.Size())
	}
	set.Add("c")
	assertSetElements(t, "零值集合 Clear 后 Add", &set, "c")
}

func TestSetNewAndAdd(t *testing.T) {
	set := NewSet(1, 2, 2, 3)
	assertSetElements(t, "NewSet 去重", set, 1, 2, 3)

	set.Add(3, 4, 4, 5)
	assertSetElements(t, "Add 去重", set, 1, 2, 3, 4, 5)

	set.Add()
	assertSetElements(t, "Add 无参数", set, 1, 2, 3, 4, 5)
}

func TestSetAddIfNotExist(t *testing.T) {
	set := NewSet("a")
	if !set.AddIfNotExist("b") {
		t.Fatal("AddIfNotExist 添加新元素应返回 true")
	}
	if set.AddIfNotExist("a") {
		t.Fatal("AddIfNotExist 添加已存在元素应返回 false")
	}
	if set.AddIfNotExist("b") {
		t.Fatal("AddIfNotExist 重复添加同一元素应返回 false")
	}
	assertSetElements(t, "AddIfNotExist", set, "a", "b")

	var zero Set[int]
	if !zero.AddIfNotExist(1) {
		t.Fatal("零值集合 AddIfNotExist 添加新元素应返回 true")
	}
	if zero.AddIfNotExist(1) {
		t.Fatal("零值集合 AddIfNotExist 添加已存在元素应返回 false")
	}
	assertSetElements(t, "零值集合 AddIfNotExist", &zero, 1)
}

func TestSetRemoveAndContains(t *testing.T) {
	set := NewSet(1, 2, 3)
	if !set.Contains(2) {
		t.Fatal("Contains 未找到存在的元素")
	}
	if set.Contains(9) {
		t.Fatal("Contains 找到了不存在的元素")
	}

	set.Remove(2, 9)
	assertSetElements(t, "Remove 忽略不存在元素", set, 1, 3)

	set.Remove()
	assertSetElements(t, "Remove 无参数", set, 1, 3)

	set.Remove(1, 3)
	if set.Size() != 0 {
		t.Fatalf("Remove 全部元素后 Size = %d，期望 0", set.Size())
	}
}

func TestSetClear(t *testing.T) {
	set := NewSet(1, 2, 3)
	set.Clear()
	if set.Size() != 0 {
		t.Fatalf("Clear 后 Size = %d，期望 0", set.Size())
	}
	if set.Contains(1) {
		t.Fatal("Clear 后不应包含原元素")
	}
	set.Add(4, 5)
	assertSetElements(t, "Clear 后继续使用", set, 4, 5)
}

func TestSetSlice(t *testing.T) {
	set := NewSet(3, 1, 2)
	items := set.Slice()
	if len(items) != 3 {
		t.Fatalf("Slice 长度 = %d，期望 3", len(items))
	}
	seen := make(map[int]struct{}, len(items))
	for _, item := range items {
		seen[item] = struct{}{}
	}
	if len(seen) != 3 {
		t.Fatalf("Slice 出现重复元素：%v", items)
	}
	for _, want := range []int{1, 2, 3} {
		if _, ok := seen[want]; !ok {
			t.Fatalf("Slice 缺少元素 %d：%v", want, items)
		}
	}
}

func TestSetJoin(t *testing.T) {
	if got := NewSet(42).Join(","); got != "42" {
		t.Fatalf("单元素 Join = %q，期望 %q", got, "42")
	}
	if got := NewSet[string]().Join("-"); got != "" {
		t.Fatalf("空集合 Join = %q，期望空字符串", got)
	}

	joined := NewSet(1, 2, 3).Join("-")
	parts := strings.Split(joined, "-")
	if len(parts) != 3 {
		t.Fatalf("Join = %q，期望 3 个元素", joined)
	}
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		seen[part] = struct{}{}
	}
	for _, want := range []string{"1", "2", "3"} {
		if _, ok := seen[want]; !ok {
			t.Fatalf("Join = %q，缺少元素 %q", joined, want)
		}
	}
}

func TestSetUnion(t *testing.T) {
	a := NewSet(1, 2)
	b := NewSet(2, 3)
	result := a.Union(b)
	assertSetElements(t, "Union", result, 1, 2, 3)
	assertSetElements(t, "Union 不修改接收者", a, 1, 2)
	assertSetElements(t, "Union 不修改 other", b, 2, 3)

	result.Add(4)
	assertSetElements(t, "Union 结果独立", a, 1, 2)
	assertSetElements(t, "Union 结果独立（other）", b, 2, 3)

	assertSetElements(t, "Union(nil)", a.Union(nil), 1, 2)
	assertSetElements(t, "Union 空集合", a.Union(NewSet[int]()), 1, 2)
	assertSetElements(t, "Union 自身", a.Union(a), 1, 2)
	assertSetElements(t, "空集合 Union", NewSet[int]().Union(b), 2, 3)
}

func TestSetIntersect(t *testing.T) {
	a := NewSet(1, 2, 3, 4)
	b := NewSet(2, 4, 6)
	result := a.Intersect(b)
	assertSetElements(t, "Intersect", result, 2, 4)
	assertSetElements(t, "Intersect 不修改接收者", a, 1, 2, 3, 4)
	assertSetElements(t, "Intersect 不修改 other", b, 2, 4, 6)

	assertSetElements(t, "Intersect(nil)", a.Intersect(nil))
	assertSetElements(t, "Intersect 空集合", a.Intersect(NewSet[int]()))
	assertSetElements(t, "Intersect 无交集", NewSet(1).Intersect(NewSet(2)))
	assertSetElements(t, "Intersect 自身", a.Intersect(a), 1, 2, 3, 4)
	assertSetElements(t, "空集合 Intersect", NewSet[int]().Intersect(b))
}

func TestSetDifference(t *testing.T) {
	a := NewSet(1, 2, 3)
	b := NewSet(2, 4)
	result := a.Difference(b)
	assertSetElements(t, "Difference", result, 1, 3)
	assertSetElements(t, "Difference 不修改接收者", a, 1, 2, 3)
	assertSetElements(t, "Difference 不修改 other", b, 2, 4)

	clone := a.Difference(nil)
	assertSetElements(t, "Difference(nil)", clone, 1, 2, 3)
	clone.Add(4)
	assertSetElements(t, "Difference(nil) 结果独立", a, 1, 2, 3)

	assertSetElements(t, "Difference 空集合", a.Difference(NewSet[int]()), 1, 2, 3)
	assertSetElements(t, "Difference 自身", a.Difference(a))
	assertSetElements(t, "空集合 Difference", NewSet[int]().Difference(b))
}

func TestSetClone(t *testing.T) {
	original := NewSet("a", "b")
	clone := original.Clone()
	assertSetElements(t, "Clone", clone, "a", "b")

	clone.Add("c")
	assertSetElements(t, "Clone 修改不影响原集合", original, "a", "b")

	original.Add("d")
	assertSetElements(t, "原集合修改不影响 Clone", clone, "a", "b", "c")

	var zero Set[int]
	zeroClone := zero.Clone()
	zeroClone.Add(1)
	if zero.Size() != 0 {
		t.Fatalf("零值集合 Clone 被修改后原集合 Size = %d，期望 0", zero.Size())
	}
}

func TestSetRange(t *testing.T) {
	set := NewSet(1, 2, 3, 4)

	seen := make(map[int]int, 4)
	set.Range(func(item int) bool {
		seen[item]++
		return true
	})
	if len(seen) != 4 {
		t.Fatalf("Range 遍历到 %d 个不同元素，期望 4", len(seen))
	}
	for item, count := range seen {
		if count != 1 {
			t.Fatalf("Range 元素 %d 被遍历 %d 次，期望 1 次", item, count)
		}
	}

	calls := 0
	set.Range(func(item int) bool {
		calls++
		return calls < 2
	})
	if calls != 2 {
		t.Fatalf("Range 提前停止后回调次数 = %d，期望 2", calls)
	}

	sum := 0
	set.Range(func(item int) bool {
		sum += item
		return true
	})
	if sum != 10 {
		t.Fatalf("Range 全量遍历求和 = %d，期望 10", sum)
	}

	set.Range(nil) // nil 回调不应 panic
}

func TestSetConcurrent(t *testing.T) {
	const (
		goroutines   = 8
		perGoroutine = 100
	)
	set := NewSet[int]()
	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for j := 0; j < perGoroutine; j++ {
				value := base*perGoroutine + j
				set.Add(value)
				if !set.Contains(value) {
					t.Errorf("并发 Add 后未找到元素 %d", value)
					return
				}
				_ = set.Size()
				if j%20 == 0 {
					_ = set.Slice()
					set.Range(func(int) bool { return true })
				}
			}
		}(i)
	}
	wg.Wait()
	if set.Size() != goroutines*perGoroutine {
		t.Fatalf("并发 Add 后 Size = %d，期望 %d", set.Size(), goroutines*perGoroutine)
	}
}
