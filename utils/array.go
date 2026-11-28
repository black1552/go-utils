package utils

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"strings"
)

// Number 是 Go 内置数值类型的约束，用于 ArrSum、ArrAverage 等数值聚合函数。
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// ArrContains 判断切片中是否包含指定元素，元素使用 == 比较。
//
// 示例：
//
//	ok := utils.ArrContains([]int{1, 2, 3}, 2) // true
func ArrContains[T comparable](slice []T, value T) bool {
	return ArrIndexOf(slice, value) >= 0
}

// ArrIndexOf 返回指定元素首次出现的下标，不存在时返回 -1。
//
// 示例：
//
//	idx := utils.ArrIndexOf([]string{"a", "b", "a"}, "a") // 0
func ArrIndexOf[T comparable](slice []T, value T) int {
	for i, v := range slice {
		if v == value {
			return i
		}
	}
	return -1
}

// ArrLastIndexOf 返回指定元素最后一次出现的下标，不存在时返回 -1。
//
// 示例：
//
//	idx := utils.ArrLastIndexOf([]string{"a", "b", "a"}, "a") // 2
func ArrLastIndexOf[T comparable](slice []T, value T) int {
	for i := len(slice) - 1; i >= 0; i-- {
		if slice[i] == value {
			return i
		}
	}
	return -1
}

// ArrCount 统计指定元素在切片中出现的次数。
//
// 示例：
//
//	n := utils.ArrCount([]int{1, 2, 2, 3}, 2) // 2
func ArrCount[T comparable](slice []T, value T) int {
	n := 0
	for _, v := range slice {
		if v == value {
			n++
		}
	}
	return n
}

// ArrCountFunc 统计满足条件的元素个数。
//
// 示例：
//
//	even := utils.ArrCountFunc([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 }) // 2
func ArrCountFunc[T any](slice []T, pred func(T) bool) int {
	n := 0
	for _, v := range slice {
		if pred(v) {
			n++
		}
	}
	return n
}

// ArrUnique 去除重复元素，并保持元素首次出现的顺序。
//
// 示例：
//
//	utils.ArrUnique([]int{1, 2, 1, 3}) // [1 2 3]
func ArrUnique[T comparable](slice []T) []T {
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

// ArrReverse 返回元素顺序反转后的新切片，不修改原切片。
//
// 示例：
//
//	utils.ArrReverse([]int{1, 2, 3}) // [3 2 1]
func ArrReverse[T any](slice []T) []T {
	result := make([]T, len(slice))
	for i, v := range slice {
		result[len(slice)-1-i] = v
	}
	return result
}

// ArrReverseInPlace 原地反转切片，并返回反转后的切片本身。
//
// 示例：
//
//	nums := []int{1, 2, 3}
//	utils.ArrReverseInPlace(nums) // [3 2 1]，nums 同时被改为 [3 2 1]
func ArrReverseInPlace[T any](slice []T) []T {
	for i, j := 0, len(slice)-1; i < j; i, j = i+1, j-1 {
		slice[i], slice[j] = slice[j], slice[i]
	}
	return slice
}

// ArrClone 返回切片的浅拷贝副本，原切片为 nil 时返回 nil。
//
// 示例：
//
//	clone := utils.ArrClone([]int{1, 2, 3}) // [1 2 3]，修改 clone 不影响原切片
func ArrClone[T any](slice []T) []T {
	if slice == nil {
		return nil
	}
	return append([]T(nil), slice...)
}

// ArrFilter 返回由满足条件的元素组成的新切片。
//
// 示例：
//
//	utils.ArrFilter([]int{1, 2, 3, 4}, func(v int) bool { return v > 2 }) // [3 4]
func ArrFilter[T any](slice []T, pred func(T) bool) []T {
	result := make([]T, 0, len(slice))
	for _, v := range slice {
		if pred(v) {
			result = append(result, v)
		}
	}
	return result
}

// ArrMap 将每个元素映射为新值，并返回映射后的新切片。
//
// 示例：
//
//	utils.ArrMap([]int{1, 2, 3}, func(v int) int { return v * 2 }) // [2 4 6]
func ArrMap[T, R any](slice []T, fn func(T) R) []R {
	result := make([]R, len(slice))
	for i, v := range slice {
		result[i] = fn(v)
	}
	return result
}

// ArrReduce 以 init 为初始值依次累积处理每个元素，返回最终的累积结果。
//
// 示例：
//
//	sum := utils.ArrReduce([]int{1, 2, 3}, 0, func(acc, v int) int { return acc + v }) // 6
func ArrReduce[T, A any](slice []T, init A, fn func(A, T) A) A {
	acc := init
	for _, v := range slice {
		acc = fn(acc, v)
	}
	return acc
}

// ArrForEach 遍历切片并对每个元素执行回调。
//
// 示例：
//
//	total := 0
//	utils.ArrForEach([]int{1, 2, 3}, func(v int) { total += v }) // total == 6
func ArrForEach[T any](slice []T, fn func(T)) {
	for _, v := range slice {
		fn(v)
	}
}

// ArrFind 返回第一个满足条件的元素；不存在时返回零值和 false。
//
// 示例：
//
//	v, ok := utils.ArrFind([]int{1, 2, 3}, func(v int) bool { return v > 1 }) // 2, true
func ArrFind[T any](slice []T, pred func(T) bool) (T, bool) {
	for _, v := range slice {
		if pred(v) {
			return v, true
		}
	}
	var zero T
	return zero, false
}

// ArrFindIndex 返回第一个满足条件的元素下标，不存在时返回 -1。
//
// 示例：
//
//	idx := utils.ArrFindIndex([]int{1, 2, 3}, func(v int) bool { return v > 1 }) // 1
func ArrFindIndex[T any](slice []T, pred func(T) bool) int {
	for i, v := range slice {
		if pred(v) {
			return i
		}
	}
	return -1
}

// ArrAny 判断切片中是否存在满足条件的元素。
//
// 示例：
//
//	ok := utils.ArrAny([]int{1, 2, 3}, func(v int) bool { return v > 2 }) // true
func ArrAny[T any](slice []T, pred func(T) bool) bool {
	return ArrFindIndex(slice, pred) >= 0
}

// ArrAll 判断切片中的所有元素是否都满足条件，空切片返回 true。
//
// 示例：
//
//	ok := utils.ArrAll([]int{2, 4, 6}, func(v int) bool { return v%2 == 0 }) // true
func ArrAll[T any](slice []T, pred func(T) bool) bool {
	for _, v := range slice {
		if !pred(v) {
			return false
		}
	}
	return true
}

// ArrNone 判断切片中是否不存在满足条件的元素。
//
// 示例：
//
//	ok := utils.ArrNone([]int{1, 3, 5}, func(v int) bool { return v%2 == 0 }) // true
func ArrNone[T any](slice []T, pred func(T) bool) bool {
	return !ArrAny(slice, pred)
}

// ArrFirst 返回切片的第一个元素；空切片返回零值和 false。
//
// 示例：
//
//	first, ok := utils.ArrFirst([]string{"a", "b"}) // "a", true
func ArrFirst[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[0], true
}

// ArrLast 返回切片的最后一个元素；空切片返回零值和 false。
//
// 示例：
//
//	last, ok := utils.ArrLast([]string{"a", "b"}) // "b", true
func ArrLast[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[len(slice)-1], true
}

// ArrChunk 按 size 将切片拆分为多个子切片，size 小于等于 0 时返回 nil。
//
// 示例：
//
//	chunks := utils.ArrChunk([]int{1, 2, 3, 4, 5}, 2) // [[1 2] [3 4] [5]]
func ArrChunk[T any](slice []T, size int) [][]T {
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

// ArrConcat 按顺序拼接多个切片，并返回新的切片。
//
// 示例：
//
//	utils.ArrConcat([]int{1, 2}, []int{3}, []int{4, 5}) // [1 2 3 4 5]
func ArrConcat[T any](parts ...[]T) []T {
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

// ArrInsert 在下标 index 处插入若干元素并返回新切片。
// index 会被限制在 [0, len(slice)] 范围内。
//
// 示例：
//
//	utils.ArrInsert([]int{1, 2, 3}, 1, 8, 9) // [1 8 9 2 3]
func ArrInsert[T any](slice []T, index int, values ...T) []T {
	index = max(0, min(index, len(slice)))
	result := make([]T, 0, len(slice)+len(values))
	result = append(result, slice[:index]...)
	result = append(result, values...)
	result = append(result, slice[index:]...)
	return result
}

// ArrRemove 删除下标 index 处的元素并返回新切片。
// index 越界时返回原切片的副本。
//
// 示例：
//
//	utils.ArrRemove([]int{1, 2, 3}, 1) // [1 3]
func ArrRemove[T any](slice []T, index int) []T {
	if index < 0 || index >= len(slice) {
		return ArrClone(slice)
	}
	result := make([]T, 0, len(slice)-1)
	result = append(result, slice[:index]...)
	result = append(result, slice[index+1:]...)
	return result
}

// ArrRemoveValue 删除所有等于 value 的元素，并返回新切片。
//
// 示例：
//
//	utils.ArrRemoveValue([]int{1, 2, 1, 3}, 1) // [2 3]
func ArrRemoveValue[T comparable](slice []T, value T) []T {
	return ArrFilter(slice, func(v T) bool {
		return v != value
	})
}

// ArrUnion 返回多个切片的并集，结果去重并保持元素首次出现的顺序。
//
// 示例：
//
//	utils.ArrUnion([]int{1, 2}, []int{2, 3}) // [1 2 3]
func ArrUnion[T comparable](parts ...[]T) []T {
	return ArrUnique(ArrConcat(parts...))
}

// ArrIntersect 返回同时存在于 a 和 b 中的元素。
// 结果去重，顺序以 a 中首次出现的顺序为准。
//
// 示例：
//
//	utils.ArrIntersect([]int{1, 2, 3}, []int{2, 3, 4}) // [2 3]
func ArrIntersect[T comparable](a, b []T) []T {
	inB := ArrToSet(b)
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

// ArrDifference 返回存在于 a 但不存在于 b 中的元素。
// 结果去重，顺序以 a 中首次出现的顺序为准。
//
// 示例：
//
//	utils.ArrDifference([]int{1, 2, 3}, []int{2}) // [1 3]
func ArrDifference[T comparable](a, b []T) []T {
	inB := ArrToSet(b)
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

// ArrSum 返回所有元素之和，空切片返回零值。
//
// 示例：
//
//	sum := utils.ArrSum([]int{1, 2, 3}) // 6
func ArrSum[T Number](slice []T) T {
	var total T
	for _, v := range slice {
		total += v
	}
	return total
}

// ArrAverage 返回所有元素的平均值，空切片返回 0。
//
// 示例：
//
//	avg := utils.ArrAverage([]float64{1, 2, 3, 4}) // 2.5
func ArrAverage[T Number](slice []T) float64 {
	if len(slice) == 0 {
		return 0
	}
	return float64(ArrSum(slice)) / float64(len(slice))
}

// ArrMax 返回切片中的最大元素；空切片返回零值和 false。
//
// 示例：
//
//	maxVal, ok := utils.ArrMax([]int{3, 1, 4, 1, 5}) // 5, true
func ArrMax[T cmp.Ordered](slice []T) (T, bool) {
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

// ArrMin 返回切片中的最小元素；空切片返回零值和 false。
//
// 示例：
//
//	minVal, ok := utils.ArrMin([]int{3, 1, 4, 1, 5}) // 1, true
func ArrMin[T cmp.Ordered](slice []T) (T, bool) {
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

// ArrSort 返回按升序排序后的新切片，不修改原切片。
//
// 示例：
//
//	utils.ArrSort([]int{3, 1, 2}) // [1 2 3]
func ArrSort[T cmp.Ordered](slice []T) []T {
	result := ArrClone(slice)
	slices.Sort(result)
	return result
}

// ArrSortDesc 返回按降序排序后的新切片，不修改原切片。
//
// 示例：
//
//	utils.ArrSortDesc([]int{3, 1, 2}) // [3 2 1]
func ArrSortDesc[T cmp.Ordered](slice []T) []T {
	result := ArrClone(slice)
	slices.SortFunc(result, func(a, b T) int {
		return cmp.Compare(b, a)
	})
	return result
}

// ArrSortBy 使用自定义比较函数排序并返回新切片。
// less 用于报告元素 a 是否应排在元素 b 之前。
//
// 示例：
//
//	utils.ArrSortBy([]string{"bb", "a", "ccc"}, func(a, b string) bool { return len(a) < len(b) }) // [a bb ccc]
func ArrSortBy[T any](slice []T, less func(a, b T) bool) []T {
	result := ArrClone(slice)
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

// ArrShuffle 返回元素顺序随机打乱后的新切片，不修改原切片。
//
// 示例：
//
//	shuffled := utils.ArrShuffle([]int{1, 2, 3, 4}) // 元素随机排列，例如 [3 1 4 2]
func ArrShuffle[T any](slice []T) []T {
	result := ArrClone(slice)
	for i := len(result) - 1; i > 0; i-- {
		j := rand.IntN(i + 1)
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// ArrPartition 按条件将切片拆分为两部分，分别返回满足条件和不满足条件的元素。
//
// 示例：
//
//	even, odd := utils.ArrPartition([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 }) // [2 4], [1 3]
func ArrPartition[T any](slice []T, pred func(T) bool) (matched, unmatched []T) {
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

// ArrToMap 将切片转换为 map，keyFn 用于返回每个元素的键。
// 键重复时，后面的元素会覆盖前面的元素。
//
// 示例：
//
//	byLen := utils.ArrToMap([]string{"a", "bb", "ccc"}, func(s string) int { return len(s) }) // map[1:a 2:bb 3:ccc]
func ArrToMap[K comparable, V any](slice []V, keyFn func(V) K) map[K]V {
	result := make(map[K]V, len(slice))
	for _, v := range slice {
		result[keyFn(v)] = v
	}
	return result
}

// ArrGroupBy 按 keyFn 返回的键对元素进行分组。
//
// 示例：
//
//	groups := utils.ArrGroupBy([]string{"a", "bb", "cc"}, func(s string) int { return len(s) }) // map[1:[a] 2:[bb cc]]
func ArrGroupBy[K comparable, V any](slice []V, keyFn func(V) K) map[K][]V {
	result := make(map[K][]V)
	for _, v := range slice {
		key := keyFn(v)
		result[key] = append(result[key], v)
	}
	return result
}

// ArrToSet 将切片转换为集合，集合以 map 的键表示。
//
// 示例：
//
//	set := utils.ArrToSet([]int{1, 2, 2}) // map[1:{} 2:{}]
//	_, ok := set[1]                       // true
func ArrToSet[T comparable](slice []T) map[T]struct{} {
	result := make(map[T]struct{}, len(slice))
	for _, v := range slice {
		result[v] = struct{}{}
	}
	return result
}

// ArrCompact 去除切片中的零值元素，并保持原有顺序。
//
// 示例：
//
//	utils.ArrCompact([]int{0, 1, 0, 2, 3}) // [1 2 3]
func ArrCompact[T comparable](slice []T) []T {
	var zero T
	return ArrFilter(slice, func(v T) bool {
		return v != zero
	})
}

// ArrSliceEqual 判断两个切片的长度和元素是否完全相同，nil 与空切片视为相等。
//
// 示例：
//
//	ok := utils.ArrSliceEqual([]int{1, 2}, []int{1, 2}) // true
func ArrSliceEqual[T comparable](a, b []T) bool {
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

// ArrSubSlice 返回切片 [start, end) 范围的新切片，越界范围会被自动截断。
//
// 示例：
//
//	sub := utils.ArrSubSlice([]int{0, 1, 2, 3, 4}, 1, 3) // [1 2]
func ArrSubSlice[T any](slice []T, start, end int) []T {
	start = max(0, min(start, len(slice)))
	end = max(start, min(end, len(slice)))
	return append([]T(nil), slice[start:end]...)
}

// ArrJoin 使用 sep 连接切片元素的字符串表示。
//
// 示例：
//
//	s := utils.ArrJoin([]int{1, 2, 3}, ",") // "1,2,3"
func ArrJoin[T any](slice []T, sep string) string {
	parts := make([]string, len(slice))
	for i, v := range slice {
		parts[i] = ConvString(v)
	}
	return strings.Join(parts, sep)
}

// ArrRand 随机返回切片中的一个元素；空切片返回零值和 false。
//
// 示例：
//
//	v, ok := utils.ArrRand([]int{1, 2, 3}) // ok 为 true，v 为其中任意一个元素
func ArrRand[T any](slice []T) (T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, false
	}
	return slice[rand.IntN(len(slice))], true
}

// ArrRandN 随机返回 n 个互不重复的元素；n 大于切片长度时返回全部元素的随机排列。
//
// 示例：
//
//	items := utils.ArrRandN([]int{1, 2, 3, 4}, 2) // 任意 2 个不重复元素
func ArrRandN[T any](slice []T, n int) []T {
	if n <= 0 || len(slice) == 0 {
		return nil
	}
	shuffled := ArrShuffle(slice)
	if n > len(shuffled) {
		n = len(shuffled)
	}
	return shuffled[:n]
}

// ArrPop 移除并返回切片的最后一个元素。
//
// 返回元素值、剩余切片以及是否成功（空切片返回 false）。
//
// 示例：
//
//	last, rest, ok := utils.ArrPop([]int{1, 2, 3}) // 3, [1 2], true
func ArrPop[T any](slice []T) (T, []T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, nil, false
	}
	last := slice[len(slice)-1]
	return last, ArrClone(slice[:len(slice)-1]), true
}

// ArrShift 移除并返回切片的第一个元素。
//
// 返回元素值、剩余切片以及是否成功（空切片返回 false）。
//
// 示例：
//
//	first, rest, ok := utils.ArrShift([]int{1, 2, 3}) // 1, [2 3], true
func ArrShift[T any](slice []T) (T, []T, bool) {
	if len(slice) == 0 {
		var zero T
		return zero, nil, false
	}
	first := slice[0]
	return first, ArrClone(slice[1:]), true
}
