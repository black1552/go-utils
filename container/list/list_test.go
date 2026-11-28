package list

import (
	"reflect"
	"testing"
)

// assertEqual 比较列表的当前元素与期望切片是否一致。
func assertEqual[T any](t *testing.T, l *List[T], want []T) {
	t.Helper()
	got := l.Slice()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("列表内容 = %v，期望 %v", got, want)
	}
}

func TestNewAndSize(t *testing.T) {
	empty := New[int]()
	if !empty.IsEmpty() {
		t.Fatal("New[int]() 应当为空列表")
	}
	if got := empty.Size(); got != 0 {
		t.Fatalf("空列表 Size = %d，期望 0", got)
	}

	l := New(1, 2, 3)
	if got := l.Size(); got != 3 {
		t.Fatalf("Size = %d，期望 3", got)
	}
	if l.IsEmpty() {
		t.Fatal("非空列表 IsEmpty 应当返回 false")
	}
	assertEqual(t, l, []int{1, 2, 3})

	// New 必须复制元素，不能与调用方共享底层数组。
	src := []int{7, 8}
	fromSlice := New(src...)
	src[0] = 100
	assertEqual(t, fromSlice, []int{7, 8})
}

func TestPushAndPop(t *testing.T) {
	l := New[int]()
	l.Push(1)
	l.Push(2, 3)
	assertEqual(t, l, []int{1, 2, 3})

	if v, ok := l.Pop(); !ok || v != 3 {
		t.Fatalf("Pop = (%d, %v)，期望 (3, true)", v, ok)
	}
	assertEqual(t, l, []int{1, 2})

	l.Push(4)
	assertEqual(t, l, []int{1, 2, 4})

	// 全部弹出后列表为空。
	if v, ok := l.Pop(); !ok || v != 4 {
		t.Fatalf("Pop = (%d, %v)，期望 (4, true)", v, ok)
	}
	if v, ok := l.Pop(); !ok || v != 2 {
		t.Fatalf("Pop = (%d, %v)，期望 (2, true)", v, ok)
	}
	if v, ok := l.Pop(); !ok || v != 1 {
		t.Fatalf("Pop = (%d, %v)，期望 (1, true)", v, ok)
	}
	if !l.IsEmpty() {
		t.Fatal("全部弹出后列表应为空")
	}
	if v, ok := l.Pop(); ok || v != 0 {
		t.Fatalf("空列表 Pop = (%d, %v)，期望 (0, false)", v, ok)
	}

	// 弹出后仍可继续使用。
	l.Push(9)
	assertEqual(t, l, []int{9})
}

func TestPushFrontAndPopFront(t *testing.T) {
	l := New(3)
	// 多个元素必须保持传入顺序。
	l.PushFront(1, 2)
	assertEqual(t, l, []int{1, 2, 3})

	l.PushFront(0)
	assertEqual(t, l, []int{0, 1, 2, 3})

	if v, ok := l.PopFront(); !ok || v != 0 {
		t.Fatalf("PopFront = (%d, %v)，期望 (0, true)", v, ok)
	}
	assertEqual(t, l, []int{1, 2, 3})

	// PushFront 不传元素时不应改变列表。
	l.PushFront()
	assertEqual(t, l, []int{1, 2, 3})

	for _, want := range []int{1, 2, 3} {
		if v, ok := l.PopFront(); !ok || v != want {
			t.Fatalf("PopFront = (%d, %v)，期望 (%d, true)", v, ok, want)
		}
	}
	if !l.IsEmpty() {
		t.Fatal("全部弹出后列表应为空")
	}
	if v, ok := l.PopFront(); ok || v != 0 {
		t.Fatalf("空列表 PopFront = (%d, %v)，期望 (0, false)", v, ok)
	}

	// 头部插入到空列表。
	strList := New[string]()
	strList.PushFront("a", "b")
	assertEqual(t, strList, []string{"a", "b"})
}

func TestGetAndSet(t *testing.T) {
	l := New("a", "b", "c")

	if v, ok := l.Get(0); !ok || v != "a" {
		t.Fatalf("Get(0) = (%q, %v)，期望 (\"a\", true)", v, ok)
	}
	if v, ok := l.Get(2); !ok || v != "c" {
		t.Fatalf("Get(2) = (%q, %v)，期望 (\"c\", true)", v, ok)
	}

	if ok := l.Set(1, "B"); !ok {
		t.Fatal("Set(1) 应当成功")
	}
	assertEqual(t, l, []string{"a", "B", "c"})

	// 越界索引：包含负数和等于长度的下标。
	for _, index := range []int{-1, 3, 100} {
		if v, ok := l.Get(index); ok || v != "" {
			t.Fatalf("Get(%d) = (%q, %v)，期望 (\"\", false)", index, v, ok)
		}
		if ok := l.Set(index, "x"); ok {
			t.Fatalf("Set(%d) 越界时应当返回 false", index)
		}
	}
	assertEqual(t, l, []string{"a", "B", "c"})
}

func TestInsertBeforeAndAfter(t *testing.T) {
	l := New(2, 4, 6)

	if ok := l.InsertBefore(0, 1); !ok {
		t.Fatal("InsertBefore(0) 应当成功")
	}
	assertEqual(t, l, []int{1, 2, 4, 6})

	if ok := l.InsertBefore(2, 3); !ok {
		t.Fatal("InsertBefore(2) 应当成功")
	}
	assertEqual(t, l, []int{1, 2, 3, 4, 6})

	if ok := l.InsertAfter(4, 7); !ok {
		t.Fatal("InsertAfter(4) 应当成功")
	}
	assertEqual(t, l, []int{1, 2, 3, 4, 6, 7})

	if ok := l.InsertAfter(5, 8); !ok {
		t.Fatal("InsertAfter(5) 应当在尾部插入")
	}
	assertEqual(t, l, []int{1, 2, 3, 4, 6, 7, 8})

	// 越界与空列表场景。
	for _, index := range []int{-1, 7, 99} {
		if ok := l.InsertBefore(index, 0); ok {
			t.Fatalf("InsertBefore(%d) 越界时应当返回 false", index)
		}
		if ok := l.InsertAfter(index, 0); ok {
			t.Fatalf("InsertAfter(%d) 越界时应当返回 false", index)
		}
	}

	empty := New[int]()
	if ok := empty.InsertBefore(0, 1); ok {
		t.Fatal("空列表 InsertBefore 应当返回 false")
	}
	if ok := empty.InsertAfter(0, 1); ok {
		t.Fatal("空列表 InsertAfter 应当返回 false")
	}
	if !empty.IsEmpty() {
		t.Fatal("空列表插入失败后应保持为空")
	}
}

func TestRemove(t *testing.T) {
	l := New(1, 2, 3, 4)

	if v, ok := l.Remove(1); !ok || v != 2 {
		t.Fatalf("Remove(1) = (%d, %v)，期望 (2, true)", v, ok)
	}
	assertEqual(t, l, []int{1, 3, 4})

	if v, ok := l.Remove(0); !ok || v != 1 {
		t.Fatalf("Remove(0) = (%d, %v)，期望 (1, true)", v, ok)
	}
	assertEqual(t, l, []int{3, 4})

	if v, ok := l.Remove(1); !ok || v != 4 {
		t.Fatalf("Remove(1) 删除尾部 = (%d, %v)，期望 (4, true)", v, ok)
	}
	assertEqual(t, l, []int{3})

	// 删除唯一元素后列表为空。
	if v, ok := l.Remove(0); !ok || v != 3 {
		t.Fatalf("Remove(0) = (%d, %v)，期望 (3, true)", v, ok)
	}
	if !l.IsEmpty() {
		t.Fatal("删除全部元素后列表应为空")
	}

	for _, index := range []int{-1, 0, 10} {
		if v, ok := l.Remove(index); ok || v != 0 {
			t.Fatalf("空列表 Remove(%d) = (%d, %v)，期望 (0, false)", index, v, ok)
		}
	}
}

func TestSliceReturnsCopy(t *testing.T) {
	l := New(1, 2, 3)

	items := l.Slice()
	if !reflect.DeepEqual(items, []int{1, 2, 3}) {
		t.Fatalf("Slice = %v，期望 [1 2 3]", items)
	}

	items[0] = 100
	items = append(items, 4)
	assertEqual(t, l, []int{1, 2, 3})
	if got := l.Size(); got != 3 {
		t.Fatalf("修改 Slice 返回值后 Size = %d，期望 3", got)
	}

	// 空列表返回空切片。
	emptyItems := New[string]().Slice()
	if emptyItems == nil {
		t.Fatal("空列表 Slice 不应返回 nil")
	}
	if len(emptyItems) != 0 {
		t.Fatalf("空列表 Slice 长度 = %d，期望 0", len(emptyItems))
	}
	if !reflect.DeepEqual(emptyItems, []string{}) {
		t.Fatalf("空列表 Slice = %v，期望空切片", emptyItems)
	}
}

func TestClear(t *testing.T) {
	l := New(1, 2, 3)
	l.Clear()
	if !l.IsEmpty() {
		t.Fatal("Clear 后列表应为空")
	}
	if got := l.Size(); got != 0 {
		t.Fatalf("Clear 后 Size = %d，期望 0", got)
	}
	if got := l.Slice(); len(got) != 0 {
		t.Fatalf("Clear 后 Slice = %v，期望空切片", got)
	}

	// 清空后仍可继续使用。
	l.Push(4)
	assertEqual(t, l, []int{4})

	// 空列表 Clear 不应 panic。
	New[int]().Clear()
}

func TestRange(t *testing.T) {
	l := New(10, 20, 30)

	var values []int
	var indexes []int
	l.Range(func(index int, value int) bool {
		indexes = append(indexes, index)
		values = append(values, value)
		return true
	})
	if !reflect.DeepEqual(values, []int{10, 20, 30}) {
		t.Fatalf("Range 遍历值 = %v，期望 [10 20 30]", values)
	}
	if !reflect.DeepEqual(indexes, []int{0, 1, 2}) {
		t.Fatalf("Range 遍历下标 = %v，期望 [0 1 2]", indexes)
	}

	// 返回 false 时立即停止，不再访问后续元素。
	var stopped []int
	l.Range(func(index int, value int) bool {
		stopped = append(stopped, value)
		return value != 20
	})
	if !reflect.DeepEqual(stopped, []int{10, 20}) {
		t.Fatalf("Range 提前停止 = %v，期望 [10 20]", stopped)
	}

	// 首个元素即返回 false。
	count := 0
	l.Range(func(index int, value int) bool {
		count++
		return false
	})
	if count != 1 {
		t.Fatalf("Range 首次即停止时回调次数 = %d，期望 1", count)
	}

	// 空列表与 nil 回调不应 panic。
	New[int]().Range(func(index int, value int) bool {
		t.Fatal("空列表 Range 不应调用回调")
		return true
	})
	l.Range(nil)
}

func TestNilElements(t *testing.T) {
	type node struct {
		value int
	}

	l := New[*node](nil, &node{value: 1}, nil)
	if got := l.Size(); got != 3 {
		t.Fatalf("Size = %d，期望 3", got)
	}

	v, ok := l.Get(0)
	if !ok || v != nil {
		t.Fatalf("Get(0) = (%v, %v)，期望 (nil, true)", v, ok)
	}
	if v, ok := l.Get(1); !ok || v == nil || v.value != 1 {
		t.Fatalf("Get(1) = (%v, %v)，期望非 nil 且 value 为 1", v, ok)
	}

	if ok := l.Set(0, &node{value: 2}); !ok {
		t.Fatal("Set(0) 应当成功")
	}
	if v, _ := l.Get(0); v == nil || v.value != 2 {
		t.Fatalf("Set 后 Get(0) = %v，期望 value 为 2", v)
	}

	if ok := l.InsertAfter(0, nil); !ok {
		t.Fatal("InsertAfter 插入 nil 元素应当成功")
	}
	if got := l.Size(); got != 4 {
		t.Fatalf("插入 nil 元素后 Size = %d，期望 4", got)
	}
	if v, ok := l.Get(1); !ok || v != nil {
		t.Fatalf("Get(1) = (%v, %v)，期望 (nil, true)", v, ok)
	}

	if v, ok := l.Remove(1); !ok || v != nil {
		t.Fatalf("Remove(1) = (%v, %v)，期望 (nil, true)", v, ok)
	}

	// 含 nil 元素的列表可正常遍历并提前停止。
	var visited []*node
	l.Range(func(index int, value *node) bool {
		visited = append(visited, value)
		return index < 1
	})
	if len(visited) != 2 {
		t.Fatalf("Range 回调次数 = %d，期望 2", len(visited))
	}

	l.Clear()
	if !l.IsEmpty() {
		t.Fatal("Clear 后列表应为空")
	}
}

func TestEmptyList(t *testing.T) {
	l := New[int]()

	if !l.IsEmpty() {
		t.Fatal("新列表应为空")
	}
	if got := l.Size(); got != 0 {
		t.Fatalf("Size = %d，期望 0", got)
	}
	if got := l.Slice(); len(got) != 0 {
		t.Fatalf("Slice = %v，期望空切片", got)
	}
	if v, ok := l.Get(0); ok || v != 0 {
		t.Fatalf("空列表 Get(0) = (%d, %v)，期望 (0, false)", v, ok)
	}
	if ok := l.Set(0, 1); ok {
		t.Fatal("空列表 Set 应当返回 false")
	}
	if v, ok := l.Remove(0); ok || v != 0 {
		t.Fatalf("空列表 Remove(0) = (%d, %v)，期望 (0, false)", v, ok)
	}
	if v, ok := l.Pop(); ok || v != 0 {
		t.Fatalf("空列表 Pop = (%d, %v)，期望 (0, false)", v, ok)
	}
	if v, ok := l.PopFront(); ok || v != 0 {
		t.Fatalf("空列表 PopFront = (%d, %v)，期望 (0, false)", v, ok)
	}
}

// 覆盖尾部与头部交替操作，确认下标计算正确。
func TestMixedOperations(t *testing.T) {
	l := New[int]()
	l.Push(2)
	l.PushFront(1)
	l.Push(3)
	l.InsertAfter(0, 10)
	l.InsertBefore(2, 20)
	assertEqual(t, l, []int{1, 10, 20, 2, 3})
}
