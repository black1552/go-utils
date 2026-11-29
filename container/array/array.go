// Package array 提供泛型数组/切片操作工具。
package array

import (
	"cmp"
	"github.com/black1552/go-utils/util/conv"
	"math/rand/v2"
	"slices"
	"strings"
)

// Number 是 Go 内置数值类型的约束，用于 Sum、Average 等数值聚合函数。
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// Contains 判断切片中是否包含指定元素，元素使用 == 比较。
//
// 示例：
//
//	ok := array.Contains([]int{1, 2, 3}, 2) // true
func Contains[T comparable](slice []T, value T) bool {
	return IndexOf(slice, value) >= 0
}

// IndexOf 返回指定元素首次出现的下标，不存在时返回 -1。
//
// 示例：
//
//	idx := array.IndexOf([]string{"a", "b", "a"}, "a") // 0
func IndexOf[T comparable](slice []T, value T) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// LastIndexOf 返回指定元素最后一次出现的下标，不存在时返回 -1。
//
// 示例：
//
//	idx := array.LastIndexOf([]string{"a", "b", "a"}, "a") // 2
func LastIndexOf[T comparable](slice []T, value T) int {
	for i := len(slice) - 1; i >= 0; i-- {
		if slice[i] == value {
			return i
		}
	}
	return -1
}

// Count 统计指定元素在切片中出现的次数。
//
// 示例：
//
//	n := array.Count([]int{1, 2, 2, 3}, 2) // 2
func Count[T comparable](slice []T, value T) int {
	n := 0
	for _, v := range slice {
		if v == value {
			n++
		}
	}
	return n
}

// CountFunc 统计满足条件的元素个数。
//
// 示例：
//
//	even := array.CountFunc([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 }) // 2
func CountFunc[T any](slice []T, pred func(T) bool) int {
	n := 0
	for _, v := range slice {
		if pred(v) {
			n++
		}
	}
	return n
}

// Unique 去除重复元素，并保持元素首次出现的顺序。
//
// 示例：
//
//	array.Unique([]int{1, 2, 1, 3}) // [1 2 3]
func Unique[T comparable](slice []T) []T {
	result := make([]T, 0, len(slice))
	seen := make(map[T]struct{}, len(slice))
	for _, v := range slice {
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

// Reverse 返回元素顺序反转后的新切片，不修改原切片。
//
// 示例：
//
//	array.Reverse([]int{1, 2, 3}) // [3 2 1]
func Reverse[T any](slice []T) []T {
	result := make([]T, len(slice))
	for i, v := range slice {
		result[len(slice)-1-i] = v
	}
	return result
}

// ReverseInPlace 原地反转切片，并返回反转后的切片本身。
//
// 示例：
//
//	nums := []int{1, 2, 3}
//	array.ReverseInPlace(nums) // [3 2 1]，nums 同时被改为 [3 2 1]
func ReverseInPlace[T any](slice []T) []T {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
	return slice
}

// Clone 返回切片的浅拷贝副本，原切片为 nil 时返回 nil。
//
// 示例：
//
//	clone := array.Clone([]int{1, 2, 3}) // [1 2 3]，修改 clone 不影响原切片
func Clone[T any](slice []T) []T {
	if slice == nil {
		return nil
	}
	return append([]T(nil), slice...)
}

// Filter 返回由满足条件的元素组成的新切片。
//
// 示例：
//
//	array.Filter([]int{1, 2, 3, 4}, func(v int) bool { return v > 2 }) // [3 4]
func Filter[T any](slice []T, pred func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map 将每个元素映射为新值，并返回映射后的新切片。
//
// 示例：
//
//	array.Map([]int{1, 2, 3}, func(v int) int { return v * 2 }) // [2 4 6]
func Map[T, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// Reduce 以 init 为初始值依次累积处理每个元素，返回最终的累积结果。
//
// 示例：
//
//	sum := array.Reduce([]int{1, 2, 3}, 0, func(acc, v int) int { return acc + v }) // 6
func Reduce[T, A any](slice []T, init A, fn func(A, T) A) A {
	acc := init
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// ForEach 遍历切片并对每个元素执行回调。
//
// 示例：
//
//	total := 0
//	array.ForEach([]int{1, 2, 3}, func(v int) { total += v }) // total == 6
func ForEach[T any](slice []T, fn func(T)) {
	for _, v := range slice {
		fn(v)
	}
}

// Find 返回第一个满足条件的元素；不存在时返回零值和 false。
//
// 示例：
//
//	v, ok := array.Find([]int{1, 2, 3}, func(v int) bool { return v > 1 }) // 2, true
func Find[T any](slice []T, pred func(T) bool) (T, bool) {
	for _, v := range slice {
		if pred(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// FindIndex 返回第一个满足条件的元素下标，不存在时返回 -1。
//
// 示例：
//
//	idx := array.FindIndex([]int{1, 2, 3}, func(v int) bool { return v > 1 }) // 1
func FindIndex[T any](slice []T, pred func(T) bool) int {
	for i, v := range slice {
		if pred(v) {
			return i
		}
	}
	return -1
}

// Any 判断切片中是否存在满足条件的元素。
//
// 示例：
//
//	ok := array.Any([]int{1, 2, 3}, func(v int) bool { return v > 2 }) // true
func Any[T any](slice []T, pred func(T) bool) bool {
	return FindIndex(slice, pred) >= 0
}

// All 判断切片中的所有元素是否都满足条件，空切片返回 true。
//
// 示例：
//
//	ok := array.All([]int{2, 4, 6}, func(v int) bool { return v%2 == 0 }) // true
func All[T any](slice []T, pred func(T) bool) bool {
	for _, v := range slice {
		if !pred(v) {
			return false
		}
	}
	return true
}

// None 判断切片中是否不存在满足条件的元素。
//
// 示例：
//
//	ok := array.None([]int{1, 3, 5}, func(v int) bool { return v%2 == 0 }) // true
func None[T any](slice []T, pred func(T) bool) bool {
	return !Any(slice, pred)
}

// First 返回切片的第一个元素；空切片返回零值和 false。
//
// 示例：
//
//	first, ok := array.First([]string{"a", "b"}) // "a", true
func First[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[0], true
}

// Last 返回切片的最后一个元素；空切片返回零值和 false。
//
// 示例：
//
//	last, ok := array.Last([]string{"a", "b"}) // "b", true
func Last[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[len(slice)-1], true
}

// Chunk 按 size 将切片拆分为多个子切片，size 小于等于 0 时返回 nil。
//
// 示例：
//
//	chunks := array.Chunk([]int{1, 2, 3, 4, 5}, 2) // [[1 2] [3 4] [5]]
func Chunk[T any](slice []T, size int) [][]T {
	if size <= 0 {
		return nil
	}
	chunks := make([][]T, 0, (len(slice)+size-1)/size)
	for start := 0; start < len(slice); start += size {
		end := min(start+size, len(slice))
		chunks = append(chunks, slice[start:end])
	}
	return chunks
}

// Concat 按顺序拼接多个切片，并返回新的切片。
//
// 示例：
//
//	array.Concat([]int{1, 2}, []int{3}, []int{4, 5}) // [1 2 3 4 5]
func Concat[T any](parts ...[]T) []T {
	total := 0
	for _, part := range parts {
		total += len(part)
	}
	result := make([]T, 0, total)
	for _, part := range parts {
		result = append(result, part...)
	}
	return result
}

// Insert 在下标 index 处插入若干元素并返回新切片。
// index 会被限制在 [0, len(slice)] 范围内。
//
// 示例：
//
//	array.Insert([]int{1, 2, 3}, 1, 8, 9) // [1 8 9 2 3]
func Insert[T any](slice []T, index int, values ...T) []T {
	index = max(0, min(index, len(slice)))
	result := make([]T, 0, len(slice)+len(values))
	result = append(result, slice[:index]...)
	result = append(result, values...)
	result = append(result, slice[index:]...)
	return result
}

// Remove 删除下标 index 处的元素并返回新切片。
// index 越界时返回原切片的副本。
//
// 示例：
//
//	array.Remove([]int{1, 2, 3}, 1) // [1 3]
func Remove[T any](slice []T, index int) []T {
	if index < 0 || index >= len(slice) {
		return Clone(slice)
	}
	result := make([]T, 0, len(slice)-1)
	result = append(result, slice[:index]...)
	result = append(result, slice[index+1:]...)
	return result
}

// RemoveValue 删除所有等于 value 的元素，并返回新切片。
//
// 示例：
//
//	array.RemoveValue([]int{1, 2, 1, 3}, 1) // [2 3]
func RemoveValue[T comparable](slice []T, value T) []T {
	return Filter(slice, func(v T) bool {
		return v != value
	})
}

// Union 返回多个切片的并集，结果去重并保持元素首次出现的顺序。
//
// 示例：
//
//	array.Union([]int{1, 2}, []int{2, 3}) // [1 2 3]
func Union[T comparable](parts ...[]T) []T {
	return Unique(Concat(parts...))
}

// Intersect 返回同时存在于 a 和 b 中的元素。
// 结果去重，顺序以 a 中首次出现的顺序为准。
//
// 示例：
//
//	array.Intersect([]int{1, 2, 3}, []int{2, 3, 4}) // [2 3]
func Intersect[T comparable](a, b []T) []T {
	inB := ToSet(b)
	result := make([]T, 0, len(a))
	seen := make(map[T]struct{}, len(a))
	for _, v := range a {
		if _, ok := inB[v]; !ok {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

// Difference 返回存在于 a 但不存在于 b 中的元素。
// 结果去重，顺序以 a 中首次出现的顺序为准。
//
// 示例：
//
//	array.Difference([]int{1, 2, 3}, []int{2}) // [1 3]
func Difference[T comparable](a, b []T) []T {
	inB := ToSet(b)
	result := make([]T, 0, len(a))
	seen := make(map[T]struct{}, len(a))
	for _, v := range a {
		if _, ok := inB[v]; ok {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		result = append(result, v)
	}
	return result
}

// Sum 返回所有元素之和，空切片返回零值。
//
// 示例：
//
//	sum := array.Sum([]int{1, 2, 3}) // 6
func Sum[T Number](slice []T) T {
	var total T
	for _, v := range slice {
		total += v
	}
	return total
}

// Average 返回所有元素的平均值，空切片返回 0。
//
// 示例：
//
//	avg := array.Average([]float64{1, 2, 3, 4}) // 2.5
func Average[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	return float64(Sum(slice)) / float64(len(slice))
}

// Max 返回切片中的最大元素；空切片返回零值和 false。
//
// 示例：
//
//	maxVal, ok := array.Max([]int{3, 1, 4, 1, 5}) // 5, true
func Max[T cmp.Ordered](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	best := slice[0]
	for _, v := range slice[1:] {
		if v > best {
			best = v
		}
	}
	return best, true
}

// Min 返回切片中的最小元素；空切片返回零值和 false。
//
// 示例：
//
//	minVal, ok := array.Min([]int{3, 1, 4, 1, 5}) // 1, true
func Min[T cmp.Ordered](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	best := slice[0]
	for _, v := range slice[1:] {
		if v < best {
			best = v
		}
	}
	return best, true
}

// Sort 返回按升序排序后的新切片，不修改原切片。
//
// 示例：
//
//	array.Sort([]int{3, 1, 2}) // [1 2 3]
func Sort[T cmp.Ordered](slice []T) []T {
	result := Clone(slice)
	slices.Sort(result)
	return result
}

// SortDesc 返回按降序排序后的新切片，不修改原切片。
//
// 示例：
//
//	array.SortDesc([]int{3, 1, 2}) // [3 2 1]
func SortDesc[T cmp.Ordered](slice []T) []T {
	result := Clone(slice)
	slices.SortFunc(result, func(a, b T) int {
		return cmp.Compare(b, a)
	})
	return result
}

// SortBy 使用自定义比较函数排序并返回新切片。
// less 用于报告元素 a 是否应排在元素 b 之前。
//
// 示例：
//
//	array.SortBy([]string{"bb", "a", "ccc"}, func(a, b string) bool { return len(a) < len(b) }) // [a bb ccc]
func SortBy[T any](slice []T, less func(a, b T) bool) []T {
	result := Clone(slice)
	slices.SortFunc(result, func(a, b T) int {
		switch {
		case less(a, b):
			return -1
		case less(b, a):
			return 1
		default:
			return 0
		}
	})
	return result
}

// Shuffle 返回元素顺序随机打乱后的新切片，不修改原切片。
//
// 示例：
//
//	shuffled := array.Shuffle([]int{1, 2, 3, 4}) // 元素随机排列，例如 [3 1 4 2]
func Shuffle[T any](slice []T) []T {
	result := Clone(slice)
	for i := len(result) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// Partition 按条件将切片拆分为两部分，分别返回满足条件和不满足条件的元素。
//
// 示例：
//
//	even, odd := array.Partition([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 }) // [2 4], [1 3]
func Partition[T any](slice []T, pred func(T) bool) (matched, unmatched []T) {
	matched = make([]T, 0, len(slice))
	unmatched = make([]T, 0, len(slice))
	for _, v := range slice {
		if pred(v) {
			matched = append(matched, v)
		} else {
			unmatched = append(unmatched, v)
		}
	}
	return matched, unmatched
}

// ToMap 将切片转换为 map，keyFn 用于返回每个元素的键。
// 键重复时，后面的元素会覆盖前面的元素。
//
// 示例：
//
//	byLen := array.ToMap([]string{"a", "bb", "ccc"}, func(s string) int { return len(s) }) // map[1:a 2:bb 3:ccc]
func ToMap[K comparable, V any](slice []V, keyFn func(V) K) map[K]V {
	result := make(map[K]V, len(slice))
	for _, v := range slice {
		result[keyFn(v)] = v
	}
	return result
}

// GroupBy 按 keyFn 返回的键对元素进行分组。
//
// 示例：
//
//	groups := array.GroupBy([]string{"a", "bb", "cc"}, func(s string) int { return len(s) }) // map[1:[a] 2:[bb cc]]
func GroupBy[K comparable, V any](slice []V, keyFn func(V) K) map[K][]V {
	result := make(map[K][]V)
	for _, v := range slice {
		key := keyFn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// ToSet 将切片转换为集合，集合以 map 的键表示。
//
// 示例：
//
//	set := array.ToSet([]int{1, 2, 2}) // map[1:{} 2:{}]
//	_, ok := set[1]                       // true
func ToSet[T comparable](slice []T) map[T]struct{} {
	result := make(map[T]struct{}, len(slice))
	for _, v := range slice {
		result[v] = struct{}{}
	}
	return result
}

// Compact 去除切片中的零值元素，并保持原有顺序。
//
// 示例：
//
//	array.Compact([]int{0, 1, 0, 2, 3}) // [1 2 3]
func Compact[T comparable](slice []T) []T {
	var zero T
	return Filter(slice, func(v T) bool {
		return v != zero
	})
}

// SliceEqual 判断两个切片的长度和元素是否完全相同，nil 与空切片视为相等。
//
// 示例：
//
//	ok := array.SliceEqual([]int{1, 2}, []int{1, 2}) // true
func SliceEqual[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SubSlice 返回切片 [start, end) 范围的新切片，越界范围会被自动截断。
//
// 示例：
//
//	sub := array.SubSlice([]int{0, 1, 2, 3, 4}, 1, 3) // [1 2]
func SubSlice[T any](slice []T, start, end int) []T {
	start = max(0, min(start, len(slice)))
	end = max(start, min(end, len(slice)))
	return append([]T(nil), slice[start:end]...)
}

// Join 使用 sep 连接切片元素的字符串表示。
//
// 示例：
//
//	s := array.Join([]int{1, 2, 3}, ",") // "1,2,3"
func Join[T any](slice []T, sep string) string {
	parts := make([]string, len(slice))
	for i, v := range slice {
		parts[i] = conv.String(v)
	}
	return strings.Join(parts, sep)
}

// Rand 随机返回切片中的一个元素；空切片返回零值和 false。
//
// 示例：
//
//	v, ok := array.Rand([]int{1, 2, 3}) // ok 为 true，v 为其中任意一个元素
func Rand[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[rand.IntN(len(slice))], true
}

// RandN 随机返回 n 个互不重复的元素；n 大于切片长度时返回全部元素的随机排列。
//
// 示例：
//
//	items := array.RandN([]int{1, 2, 3, 4}, 2) // 任意 2 个不重复元素
func RandN[T any](slice []T, n int) []T {
	if n <= 0 || len(slice) == 0 {
		return nil
	}
	shuffled := Shuffle(slice)
	if n > len(shuffled) {
		n = len(shuffled)
	}
	return shuffled[:n]
}

// Pop 移除并返回切片的最后一个元素。
//
// 返回元素值、剩余切片以及是否成功（空切片返回 false）。
//
// 示例：
//
//	last, rest, ok := array.Pop([]int{1, 2, 3}) // 3, [1 2], true
func Pop[T any](slice []T) (T, []T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, nil, false
	}
	last := slice[len(slice)-1]
	return last, Clone(slice[:len(slice)-1]), true
}

// Shift 移除并返回切片的第一个元素。
//
// 返回元素值、剩余切片以及是否成功（空切片返回 false）。
//
// 示例：
//
//	first, rest, ok := array.Shift([]int{1, 2, 3}) // 1, [2 3], true
func Shift[T any](slice []T) (T, []T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, nil, false
	}
	first := slice[0]
	return first, Clone(slice[1:]), true
}
