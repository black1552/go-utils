// Package list 提供基于切片的泛型列表。
package list

// List 是泛型列表，底层使用切片实现，非并发安全。
//
// 示例：
//
//	var l list.List[int]
//	l.Push(1, 2)
type List[T any] struct {
	data []T
}

// New 创建并返回一个列表，传入的元素会被复制到列表内部，不会与调用方共享底层数组。
//
// 示例：
//
//	l := list.New(1, 2, 3)
func New[T any](items ...T) *List[T] {
	l := &List[T]{}
	if len(items) > 0 {
		l.data = make([]T, len(items))
		copy(l.data, items)
	}
	return l
}

// Push 在列表尾部追加一个或多个元素。
//
// 示例：
//
//	l.Push(4, 5)
func (l *List[T]) Push(items ...T) {
	l.data = append(l.data, items...)
}

// Pop 移除并返回列表尾部元素，列表为空时返回零值和 false。
//
// 示例：
//
//	v, ok := l.Pop()
func (l *List[T]) Pop() (T, bool) {
	if len(l.data) == 0 {
		var zero T
		return zero, false
	}
	last := len(l.data) - 1
	value := l.data[last]
	var zero T
	l.data[last] = zero
	l.data = l.data[:last]
	return value, true
}

// PushFront 在列表头部插入一个或多个元素，多个元素保持传入顺序。
//
// 示例：
//
//	l.PushFront(1, 2)
func (l *List[T]) PushFront(items ...T) {
	if len(items) == 0 {
		return
	}
	data := make([]T, 0, len(items)+len(l.data))
	data = append(data, items...)
	data = append(data, l.data...)
	l.data = data
}

// PopFront 移除并返回列表头部元素，列表为空时返回零值和 false。
//
// 示例：
//
//	v, ok := l.PopFront()
func (l *List[T]) PopFront() (T, bool) {
	if len(l.data) == 0 {
		var zero T
		return zero, false
	}
	value := l.data[0]
	var zero T
	l.data[0] = zero
	l.data = l.data[1:]
	return value, true
}

// Get 返回指定下标处的元素，下标越界时返回零值和 false。
//
// 示例：
//
//	v, ok := l.Get(0)
func (l *List[T]) Get(index int) (T, bool) {
	if index < 0 || index >= len(l.data) {
		var zero T
		return zero, false
	}
	return l.data[index], true
}

// Set 修改指定下标处的元素，下标越界时不做修改并返回 false。
//
// 示例：
//
//	ok := l.Set(0, 10)
func (l *List[T]) Set(index int, value T) bool {
	if index < 0 || index >= len(l.data) {
		return false
	}
	l.data[index] = value
	return true
}

// InsertBefore 在指定下标元素之前插入 value，
// 下标必须满足 0 <= index < Size()，否则不做插入并返回 false。
//
// 示例：
//
//	ok := l.InsertBefore(1, 10)
func (l *List[T]) InsertBefore(index int, value T) bool {
	if index < 0 || index >= len(l.data) {
		return false
	}
	l.data = append(l.data, value)
	copy(l.data[index+1:], l.data[index:len(l.data)-1])
	l.data[index] = value
	return true
}

// InsertAfter 在指定下标元素之后插入 value，
// 下标必须满足 0 <= index < Size()，否则不做插入并返回 false。
//
// 示例：
//
//	ok := l.InsertAfter(1, 10)
func (l *List[T]) InsertAfter(index int, value T) bool {
	if index < 0 || index >= len(l.data) {
		return false
	}
	l.data = append(l.data, value)
	copy(l.data[index+2:], l.data[index+1:len(l.data)-1])
	l.data[index+1] = value
	return true
}

// Remove 删除指定下标处的元素并返回该元素，下标越界时返回零值和 false。
//
// 示例：
//
//	v, ok := l.Remove(0)
func (l *List[T]) Remove(index int) (T, bool) {
	if index < 0 || index >= len(l.data) {
		var zero T
		return zero, false
	}
	value := l.data[index]
	copy(l.data[index:], l.data[index+1:])
	last := len(l.data) - 1
	var zero T
	l.data[last] = zero
	l.data = l.data[:last]
	return value, true
}

// Size 返回列表中的元素个数。
//
// 示例：
//
//	n := l.Size()
func (l *List[T]) Size() int {
	return len(l.data)
}

// IsEmpty 判断列表是否为空。
//
// 示例：
//
//	ok := l.IsEmpty()
func (l *List[T]) IsEmpty() bool {
	return len(l.data) == 0
}

// Slice 返回列表元素的副本，修改返回值不会影响列表；列表为空时返回空切片。
//
// 示例：
//
//	items := l.Slice()
func (l *List[T]) Slice() []T {
	items := make([]T, len(l.data))
	copy(items, l.data)
	return items
}

// Clear 清空列表中的所有元素。
//
// 示例：
//
//	l.Clear()
func (l *List[T]) Clear() {
	clear(l.data)
	l.data = nil
}

// Range 按顺序遍历列表，f 返回 false 时立即停止遍历；f 为 nil 时不做任何事。
//
// 示例：
//
//	l.Range(func(index int, value int) bool {
//		fmt.Println(index, value)
//		return true
//	})
func (l *List[T]) Range(f func(index int, value T) bool) {
	if f == nil {
		return
	}
	for index, value := range l.data {
		if !f(index, value) {
			return
		}
	}
}
