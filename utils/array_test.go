package utils

import (
	"reflect"
	"testing"
)

func TestArrContainsAndIndex(t *testing.T) {
	slice := []int{1, 2, 3, 2}
	if !ArrContains(slice, 2) {
		t.Fatal("ArrContains 未找到存在的元素")
	}
	if ArrContains(slice, 9) {
		t.Fatal("ArrContains 找到了不存在的元素")
	}
	if got := ArrIndexOf(slice, 2); got != 1 {
		t.Fatalf("ArrIndexOf = %d，期望 1", got)
	}
	if got := ArrLastIndexOf(slice, 2); got != 3 {
		t.Fatalf("ArrLastIndexOf = %d，期望 3", got)
	}
	if got := ArrIndexOf(slice, 9); got != -1 {
		t.Fatalf("ArrIndexOf 不存在时 = %d，期望 -1", got)
	}
	if got := ArrCount(slice, 2); got != 2 {
		t.Fatalf("ArrCount = %d，期望 2", got)
	}
}

func TestArrUniqueAndReverse(t *testing.T) {
	if got := ArrUnique([]int{1, 2, 1, 3, 2}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("ArrUnique = %v，期望 [1 2 3]", got)
	}
	if got := ArrReverse([]int{1, 2, 3}); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("ArrReverse = %v，期望 [3 2 1]", got)
	}
	src := []int{1, 2, 3}
	_ = ArrReverseInPlace(src)
	if !reflect.DeepEqual(src, []int{3, 2, 1}) {
		t.Fatalf("ArrReverseInPlace = %v，期望 [3 2 1]", src)
	}
}

func TestArrFilterMapReduce(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	even := ArrFilter(slice, func(v int) bool { return v%2 == 0 })
	if !reflect.DeepEqual(even, []int{2, 4}) {
		t.Fatalf("ArrFilter = %v，期望 [2 4]", even)
	}
	double := ArrMap(slice, func(v int) int { return v * 2 })
	if !reflect.DeepEqual(double, []int{2, 4, 6, 8, 10}) {
		t.Fatalf("ArrMap = %v，期望 [2 4 6 8 10]", double)
	}
	sum := ArrReduce(slice, 0, func(acc, v int) int { return acc + v })
	if sum != 15 {
		t.Fatalf("ArrReduce = %d，期望 15", sum)
	}
}

func TestArrFindAnyAllNone(t *testing.T) {
	slice := []int{1, 2, 3, 4}
	if v, ok := ArrFind(slice, func(v int) bool { return v > 2 }); !ok || v != 3 {
		t.Fatalf("ArrFind = %d, %v，期望 3, true", v, ok)
	}
	if _, ok := ArrFind(slice, func(v int) bool { return v > 9 }); ok {
		t.Fatal("ArrFind 不应找到元素")
	}
	if idx := ArrFindIndex(slice, func(v int) bool { return v == 3 }); idx != 2 {
		t.Fatalf("ArrFindIndex = %d，期望 2", idx)
	}
	if !ArrAny(slice, func(v int) bool { return v == 4 }) {
		t.Fatal("ArrAny 应为 true")
	}
	if !ArrAll(slice, func(v int) bool { return v > 0 }) {
		t.Fatal("ArrAll 应为 true")
	}
	if !ArrAll([]int{}, func(v int) bool { return false }) {
		t.Fatal("空切片的 ArrAll 应为 true")
	}
	if !ArrNone(slice, func(v int) bool { return v > 9 }) {
		t.Fatal("ArrNone 应为 true")
	}
	if v, ok := ArrFirst(slice); !ok || v != 1 {
		t.Fatalf("ArrFirst = %d, %v，期望 1, true", v, ok)
	}
	if v, ok := ArrLast(slice); !ok || v != 4 {
		t.Fatalf("ArrLast = %d, %v，期望 4, true", v, ok)
	}
	if _, ok := ArrFirst([]int{}); ok {
		t.Fatal("空切片的 ArrFirst 应返回 false")
	}
}

func TestArrChunkConcatInsertRemove(t *testing.T) {
	chunks := ArrChunk([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(chunks, want) {
		t.Fatalf("ArrChunk = %v，期望 %v", chunks, want)
	}
	if ArrChunk([]int{1}, 0) != nil {
		t.Fatal("size 为 0 时应返回 nil")
	}
	joined := ArrConcat([]int{1}, []int{2, 3}, []int{})
	if !reflect.DeepEqual(joined, []int{1, 2, 3}) {
		t.Fatalf("ArrConcat = %v，期望 [1 2 3]", joined)
	}
	inserted := ArrInsert([]int{1, 4}, 1, 2, 3)
	if !reflect.DeepEqual(inserted, []int{1, 2, 3, 4}) {
		t.Fatalf("ArrInsert = %v，期望 [1 2 3 4]", inserted)
	}
	if got := ArrInsert([]int{1, 2}, 99, 3); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("ArrInsert 越界 = %v，期望 [1 2 3]", got)
	}
	removed := ArrRemove([]int{1, 2, 3}, 1)
	if !reflect.DeepEqual(removed, []int{1, 3}) {
		t.Fatalf("ArrRemove = %v，期望 [1 3]", removed)
	}
	if got := ArrRemove([]int{1, 2}, 9); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("ArrRemove 越界 = %v，期望 [1 2]", got)
	}
	if got := ArrRemoveValue([]int{1, 2, 1, 3}, 1); !reflect.DeepEqual(got, []int{2, 3}) {
		t.Fatalf("ArrRemoveValue = %v，期望 [2 3]", got)
	}
}

func TestArrSetOperations(t *testing.T) {
	union := ArrUnion([]int{1, 2}, []int{2, 3})
	if !reflect.DeepEqual(union, []int{1, 2, 3}) {
		t.Fatalf("ArrUnion = %v，期望 [1 2 3]", union)
	}
	inter := ArrIntersect([]int{1, 2, 3, 2}, []int{2, 3, 4})
	if !reflect.DeepEqual(inter, []int{2, 3}) {
		t.Fatalf("ArrIntersect = %v，期望 [2 3]", inter)
	}
	diff := ArrDifference([]int{1, 2, 3, 1}, []int{2})
	if !reflect.DeepEqual(diff, []int{1, 3}) {
		t.Fatalf("ArrDifference = %v，期望 [1 3]", diff)
	}
}

func TestArrNumericAggregation(t *testing.T) {
	if got := ArrSum([]int{1, 2, 3}); got != 6 {
		t.Fatalf("ArrSum = %d，期望 6", got)
	}
	if got := ArrSum([]float64{}); got != 0 {
		t.Fatalf("空切片 ArrSum = %v，期望 0", got)
	}
	if got := ArrAverage([]int{1, 2, 3, 4}); got != 2.5 {
		t.Fatalf("ArrAverage = %v，期望 2.5", got)
	}
	if v, ok := ArrMax([]int{3, 9, 2}); !ok || v != 9 {
		t.Fatalf("ArrMax = %d, %v，期望 9, true", v, ok)
	}
	if v, ok := ArrMin([]string{"b", "a", "c"}); !ok || v != "a" {
		t.Fatalf("ArrMin = %s, %v，期望 a, true", v, ok)
	}
	if _, ok := ArrMax([]int{}); ok {
		t.Fatal("空切片的 ArrMax 应返回 false")
	}
}

func TestArrSortAndShuffle(t *testing.T) {
	src := []int{3, 1, 2}
	if got := ArrSort(src); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("ArrSort = %v，期望 [1 2 3]", got)
	}
	if !reflect.DeepEqual(src, []int{3, 1, 2}) {
		t.Fatalf("ArrSort 不应修改原切片，当前为 %v", src)
	}
	if got := ArrSortDesc(src); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("ArrSortDesc = %v，期望 [3 2 1]", got)
	}
	type item struct {
		name string
		age  int
	}
	items := []item{{"a", 3}, {"b", 1}, {"c", 2}}
	sorted := ArrSortBy(items, func(x, y item) bool { return x.age < y.age })
	if !reflect.DeepEqual(sorted, []item{{"b", 1}, {"c", 2}, {"a", 3}}) {
		t.Fatalf("ArrSortBy = %v", sorted)
	}
	shuffled := ArrShuffle(src)
	if len(shuffled) != len(src) {
		t.Fatalf("ArrShuffle 长度 = %d，期望 %d", len(shuffled), len(src))
	}
	if !ArrSliceEqual(ArrSort(shuffled), ArrSort(src)) {
		t.Fatalf("ArrShuffle 结果元素与原始不一致: %v", shuffled)
	}
}

func TestArrPartitionMapGroup(t *testing.T) {
	matched, unmatched := ArrPartition([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 })
	if !reflect.DeepEqual(matched, []int{2, 4}) || !reflect.DeepEqual(unmatched, []int{1, 3}) {
		t.Fatalf("ArrPartition = %v, %v", matched, unmatched)
	}

	type user struct {
		id   int
		name string
	}
	users := []user{{1, "张三"}, {2, "李四"}}
	byID := ArrToMap(users, func(u user) int { return u.id })
	if byID[2].name != "李四" {
		t.Fatalf("ArrToMap 结果不正确: %v", byID)
	}

	grouped := ArrGroupBy(users, func(u user) int { return u.id % 2 })
	if len(grouped[1]) != 1 || len(grouped[0]) != 1 {
		t.Fatalf("ArrGroupBy 结果不正确: %v", grouped)
	}

	set := ArrToSet([]int{1, 1, 2})
	if len(set) != 2 {
		t.Fatalf("ArrToSet 长度 = %d，期望 2", len(set))
	}

	if got := ArrCompact([]int{0, 1, 0, 2}); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("ArrCompact = %v，期望 [1 2]", got)
	}
	if !ArrSliceEqual(nil, []int{}) {
		t.Fatal("nil 与空切片应视为相等")
	}
	if ArrSliceEqual([]int{1}, []int{1, 2}) {
		t.Fatal("长度不同的切片不应相等")
	}
}

func TestArrSubSliceAndJoin(t *testing.T) {
	src := []int{0, 1, 2, 3, 4}
	if got := ArrSubSlice(src, 1, 3); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("ArrSubSlice = %v，期望 [1 2]", got)
	}
	if got := ArrSubSlice(src, -2, 100); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("ArrSubSlice 越界 = %v", got)
	}
	if got := ArrSubSlice(src, 3, 1); len(got) != 0 {
		t.Fatalf("start 大于 end 时应返回空切片，实际 %v", got)
	}

	if got := ArrJoin([]int{1, 2, 3}, ","); got != "1,2,3" {
		t.Fatalf("ArrJoin = %q，期望 %q", got, "1,2,3")
	}
	if got := ArrJoin([]string{"a", "b"}, "-"); got != "a-b" {
		t.Fatalf("ArrJoin 字符串 = %q", got)
	}
}

func TestArrRandAndPopShift(t *testing.T) {
	if _, ok := ArrRand([]int{}); ok {
		t.Fatal("空切片的 ArrRand 应返回 false")
	}
	if v, ok := ArrRand([]int{7}); !ok || v != 7 {
		t.Fatalf("单元素 ArrRand = %d, %v", v, ok)
	}

	if got := ArrRandN([]int{1, 2, 3}, 2); len(got) != 2 {
		t.Fatalf("ArrRandN 长度 = %d，期望 2", len(got))
	}
	if got := ArrRandN([]int{1, 2}, 5); len(got) != 2 {
		t.Fatalf("n 超过长度时应返回全部元素，实际 %v", got)
	}
	if got := ArrRandN([]int{1, 2}, 0); got != nil {
		t.Fatalf("n<=0 应返回 nil，实际 %v", got)
	}

	last, rest, ok := ArrPop([]int{1, 2, 3})
	if !ok || last != 3 || !reflect.DeepEqual(rest, []int{1, 2}) {
		t.Fatalf("ArrPop = %d, %v, %v", last, rest, ok)
	}
	if _, _, ok := ArrPop([]int{}); ok {
		t.Fatal("空切片的 ArrPop 应返回 false")
	}

	first, rest, ok := ArrShift([]int{1, 2, 3})
	if !ok || first != 1 || !reflect.DeepEqual(rest, []int{2, 3}) {
		t.Fatalf("ArrShift = %d, %v, %v", first, rest, ok)
	}
	if _, _, ok := ArrShift([]int{}); ok {
		t.Fatal("空切片的 ArrShift 应返回 false")
	}
}
