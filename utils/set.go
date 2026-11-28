package utils

import (
	"strings"
	"sync"
)

// 本文件提供基于 Go 标准库实现的并发安全泛型集合，对应 GoFrame container/gset 的核心能力。
//
// 集合内部使用 map[T]struct{} 存储元素，并通过 sync.RWMutex 保证并发安全。
// 并集、交集、差集等集合运算均返回新集合，不会修改参与运算的集合。

// ---------- 类型定义 ----------

// Set 是并发安全的泛型集合。
//
// 元素的遍历顺序不确定；Set 的零值可以直接使用，首次添加元素时会自动初始化内部存储。
//
// 示例：
//
//	set := utils.NewSet("a", "b")
//	set.Add("c")
//	fmt.Println(set.Size()) // 3
type Set[T comparable] struct {
	// mu 保护 items 的并发访问。
	mu sync.RWMutex
	// items 保存集合元素；零值时为 nil，首次添加元素时惰性初始化。
	items map[T]struct{}
}

// ---------- 创建与增删 ----------

// NewSet 创建并初始化一个集合，items 中的重复元素会被自动去重。
//
// 示例：
//
//	set := utils.NewSet(1, 2, 2, 3) // 集合元素为 1、2、3
func NewSet[T comparable](items ...T) *Set[T] {
	set := &Set[T]{
		items: make(map[T]struct{}, len(items)),
	}
	for _, item := range items {
		set.items[item] = struct{}{}
	}
	return set
}

// Add 向集合中添加一个或多个元素，已存在的元素会被忽略。
//
// 对零值 Set 调用时会自动初始化内部存储。
//
// 示例：
//
//	set := utils.NewSet[int]()
//	set.Add(1, 2) // 集合元素为 1、2
func (s *Set[T]) Add(items ...T) {
	if len(items) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = make(map[T]struct{}, len(items))
	}
	for _, item := range items {
		s.items[item] = struct{}{}
	}
}

// AddIfNotExist 添加元素并返回是否实际添加。
//
// 元素不存在时添加并返回 true，元素已存在时返回 false。
// 对零值 Set 调用时会自动初始化内部存储。
//
// 示例：
//
//	set := utils.NewSet(1)
//	ok := set.AddIfNotExist(1) // false
//	ok = set.AddIfNotExist(2)  // true
func (s *Set[T]) AddIfNotExist(item T) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
	if _, ok := s.items[item]; ok {
		return false
	}
	s.items[item] = struct{}{}
	return true
}

// Remove 从集合中删除一个或多个元素，不存在的元素会被忽略。
//
// 示例：
//
//	set := utils.NewSet(1, 2)
//	set.Remove(1, 3) // 集合元素为 2
func (s *Set[T]) Remove(items ...T) {
	if len(items) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range items {
		delete(s.items, item)
	}
}

// Contains 判断集合中是否存在指定元素。
//
// 示例：
//
//	set := utils.NewSet(1, 2)
//	ok := set.Contains(2) // true
func (s *Set[T]) Contains(item T) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.items[item]
	return ok
}

// Size 返回集合中元素的个数。
//
// 示例：
//
//	set := utils.NewSet(1, 2, 3)
//	size := set.Size() // 3
func (s *Set[T]) Size() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items)
}

// Clear 清空集合中的全部元素。
//
// 清空后集合仍可继续使用，后续添加元素时会重新初始化内部存储。
//
// 示例：
//
//	set := utils.NewSet(1, 2)
//	set.Clear()
//	fmt.Println(set.Size()) // 0
func (s *Set[T]) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = nil
}

// ---------- 读取与转换 ----------

// Slice 返回包含集合全部元素的新切片。
//
// 元素顺序不确定；集合为空时返回长度为 0 的非 nil 切片。
//
// 示例：
//
//	set := utils.NewSet(1, 2, 3)
//	items := set.Slice() // 元素顺序不确定
func (s *Set[T]) Slice() []T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]T, 0, len(s.items))
	for item := range s.items {
		items = append(items, item)
	}
	return items
}

// Join 将集合元素经 ConvString 转换为字符串后，使用 sep 连接返回。
//
// 元素顺序不确定；集合为空时返回空字符串。
//
// 示例：
//
//	set := utils.NewSet(1, 2, 3)
//	s := set.Join(",") // 例如 "1,2,3"，元素顺序不确定
func (s *Set[T]) Join(sep string) string {
	items := s.Slice()
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = ConvString(item)
	}
	return strings.Join(parts, sep)
}

// ---------- 集合运算 ----------

// Union 返回当前集合与 other 的并集（新集合），不会修改当前集合与 other。
//
// other 为 nil 时按空集合处理。
//
// 示例：
//
//	a := utils.NewSet(1, 2)
//	b := utils.NewSet(2, 3)
//	c := a.Union(b) // 集合元素为 1、2、3
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	result := NewSet(s.Slice()...)
	if other != nil {
		result.Add(other.Slice()...)
	}
	return result
}

// Intersect 返回当前集合与 other 的交集（新集合），不会修改当前集合与 other。
//
// other 为 nil 时按空集合处理，返回空集合。
//
// 示例：
//
//	a := utils.NewSet(1, 2, 3)
//	b := utils.NewSet(2, 3, 4)
//	c := a.Intersect(b) // 集合元素为 2、3
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	if other == nil {
		return result
	}
	left := s.Slice()
	right := other.Slice()
	// 遍历较小的集合并用较大集合的元素建立查找表，减少比较次数。
	smaller, larger := left, right
	if len(right) < len(left) {
		smaller, larger = right, left
	}
	lookup := make(map[T]struct{}, len(larger))
	for _, item := range larger {
		lookup[item] = struct{}{}
	}
	for _, item := range smaller {
		if _, ok := lookup[item]; ok {
			result.Add(item)
		}
	}
	return result
}

// Difference 返回属于当前集合但不属于 other 的差集（新集合），不会修改当前集合与 other。
//
// other 为 nil 时按空集合处理，返回当前集合的副本。
//
// 示例：
//
//	a := utils.NewSet(1, 2, 3)
//	b := utils.NewSet(2)
//	c := a.Difference(b) // 集合元素为 1、3
func (s *Set[T]) Difference(other *Set[T]) *Set[T] {
	result := NewSet[T]()
	if other == nil {
		return s.Clone()
	}
	excluded := make(map[T]struct{})
	for _, item := range other.Slice() {
		excluded[item] = struct{}{}
	}
	for _, item := range s.Slice() {
		if _, ok := excluded[item]; !ok {
			result.Add(item)
		}
	}
	return result
}

// Clone 返回当前集合的副本，两者互不影响。
//
// 示例：
//
//	original := utils.NewSet(1, 2)
//	cloned := original.Clone()
//	cloned.Add(3) // 不影响 original
func (s *Set[T]) Clone() *Set[T] {
	return NewSet(s.Slice()...)
}

// Range 遍历集合中的元素，遍历顺序不确定。
//
// f 返回 false 时立即停止遍历；f 为 nil 时不执行任何操作。
// 遍历基于调用时的元素快照，回调中对集合的修改不会影响本次遍历。
//
// 示例：
//
//	set := utils.NewSet(1, 2, 3)
//	set.Range(func(item int) bool {
//		fmt.Println(item)
//		return item != 2 // 返回 false 提前结束
//	})
func (s *Set[T]) Range(f func(item T) bool) {
	if f == nil {
		return
	}
	for _, item := range s.Slice() {
		if !f(item) {
			return
		}
	}
}
