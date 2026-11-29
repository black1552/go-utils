package array

import (
	"reflect"
	"testing"
)

func TestArrContainsAndIndex(t *testing.T) {
	slice := []int{1, 2, 3, 2}
	if !Contains(slice, 2) {
		t.Fatal("Contains 未找到存在的元素")
	}
	if Contains(slice, 9) {
		t.Fatal("Contains 找到了不存在的元素")
	}
	if got := IndexOf(slice, 2); got != 1 {
		t.Fatalf("IndexOf = %d，期望 1", got)
	}
	if got := LastIndexOf(slice, 2); got != 3 {
		t.Fatalf("LastIndexOf = %d，期望 3", got)
	}
	if got := IndexOf(slice, 9); got != -1 {
		t.Fatalf("IndexOf 不存在时 = %d，期望 -1", got)
	}
	if got := Count(slice, 2); got != 2 {
		t.Fatalf("Count = %d，期望 2", got)
	}
}

func TestArrUniqueAndReverse(t *testing.T) {
	if got := Unique([]int{1, 2, 1, 3, 2}); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Unique = %v，期望 [1 2 3]", got)
	}
	if got := Reverse([]int{1, 2, 3}); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("Reverse = %v，期望 [3 2 1]", got)
	}
	src := []int{1, 2, 3}
	_ = ReverseInPlace(src)
	if !reflect.DeepEqual(src, []int{3, 2, 1}) {
		t.Fatalf("ReverseInPlace = %v，期望 [3 2 1]", src)
	}
}

func TestArrFilterMapReduce(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	even := Filter(slice, func(v int) bool { return v%2 == 0 })
	if !reflect.DeepEqual(even, []int{2, 4}) {
		t.Fatalf("Filter = %v，期望 [2 4]", even)
	}
	double := Map(slice, func(v int) int { return v * 2 })
	if !reflect.DeepEqual(double, []int{2, 4, 6, 8, 10}) {
		t.Fatalf("Map = %v，期望 [2 4 6 8 10]", double)
	}
	sum := Reduce(slice, 0, func(acc, v int) int { return acc + v })
	if sum != 15 {
		t.Fatalf("Reduce = %d，期望 15", sum)
	}
}

func TestArrFindAnyAllNone(t *testing.T) {
	slice := []int{1, 2, 3, 4}
	if v, ok := Find(slice, func(v int) bool { return v > 2 }); !ok || v != 3 {
		t.Fatalf("Find = %d, %v，期望 3, true", v, ok)
	}
	if _, ok := Find(slice, func(v int) bool { return v > 9 }); ok {
		t.Fatal("Find 不应找到元素")
	}
	if idx := FindIndex(slice, func(v int) bool { return v == 3 }); idx != 2 {
		t.Fatalf("FindIndex = %d，期望 2", idx)
	}
	if !Any(slice, func(v int) bool { return v == 4 }) {
		t.Fatal("Any 应为 true")
	}
	if !All(slice, func(v int) bool { return v > 0 }) {
		t.Fatal("All 应为 true")
	}
	if !All([]int{}, func(v int) bool { return false }) {
		t.Fatal("空切片的 All 应为 true")
	}
	if !None(slice, func(v int) bool { return v > 9 }) {
		t.Fatal("None 应为 true")
	}
	if v, ok := First(slice); !ok || v != 1 {
		t.Fatalf("First = %d, %v，期望 1, true", v, ok)
	}
	if v, ok := Last(slice); !ok || v != 4 {
		t.Fatalf("Last = %d, %v，期望 4, true", v, ok)
	}
	if _, ok := First([]int{}); ok {
		t.Fatal("空切片的 First 应返回 false")
	}
}

func TestArrChunkConcatInsertRemove(t *testing.T) {
	chunks := Chunk([]int{1, 2, 3, 4, 5}, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(chunks, want) {
		t.Fatalf("Chunk = %v，期望 %v", chunks, want)
	}
	if Chunk([]int{1}, 0) != nil {
		t.Fatal("size 为 0 时应返回 nil")
	}
	joined := Concat([]int{1}, []int{2, 3}, []int{})
	if !reflect.DeepEqual(joined, []int{1, 2, 3}) {
		t.Fatalf("Concat = %v，期望 [1 2 3]", joined)
	}
	inserted := Insert([]int{1, 4}, 1, 2, 3)
	if !reflect.DeepEqual(inserted, []int{1, 2, 3, 4}) {
		t.Fatalf("Insert = %v，期望 [1 2 3 4]", inserted)
	}
	if got := Insert([]int{1, 2}, 99, 3); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Insert 越界 = %v，期望 [1 2 3]", got)
	}
	removed := Remove([]int{1, 2, 3}, 1)
	if !reflect.DeepEqual(removed, []int{1, 3}) {
		t.Fatalf("Remove = %v，期望 [1 3]", removed)
	}
	if got := Remove([]int{1, 2}, 9); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Remove 越界 = %v，期望 [1 2]", got)
	}
	if got := RemoveValue([]int{1, 2, 1, 3}, 1); !reflect.DeepEqual(got, []int{2, 3}) {
		t.Fatalf("RemoveValue = %v，期望 [2 3]", got)
	}
}

func TestArrSetOperations(t *testing.T) {
	union := Union([]int{1, 2}, []int{2, 3})
	if !reflect.DeepEqual(union, []int{1, 2, 3}) {
		t.Fatalf("Union = %v，期望 [1 2 3]", union)
	}
	inter := Intersect([]int{1, 2, 3, 2}, []int{2, 3, 4})
	if !reflect.DeepEqual(inter, []int{2, 3}) {
		t.Fatalf("Intersect = %v，期望 [2 3]", inter)
	}
	diff := Difference([]int{1, 2, 3, 1}, []int{2})
	if !reflect.DeepEqual(diff, []int{1, 3}) {
		t.Fatalf("Difference = %v，期望 [1 3]", diff)
	}
}

func TestArrNumericAggregation(t *testing.T) {
	if got := Sum([]int{1, 2, 3}); got != 6 {
		t.Fatalf("Sum = %d，期望 6", got)
	}
	if got := Sum([]float64{}); got != 0 {
		t.Fatalf("空切片 Sum = %v，期望 0", got)
	}
	if got := Average([]int{1, 2, 3, 4}); got != 2.5 {
		t.Fatalf("Average = %v，期望 2.5", got)
	}
	if v, ok := Max([]int{3, 9, 2}); !ok || v != 9 {
		t.Fatalf("Max = %d, %v，期望 9, true", v, ok)
	}
	if v, ok := Min([]string{"b", "a", "c"}); !ok || v != "a" {
		t.Fatalf("Min = %s, %v，期望 a, true", v, ok)
	}
	if _, ok := Max([]int{}); ok {
		t.Fatal("空切片的 Max 应返回 false")
	}
}

func TestArrSortAndShuffle(t *testing.T) {
	src := []int{3, 1, 2}
	if got := Sort(src); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Sort = %v，期望 [1 2 3]", got)
	}
	if !reflect.DeepEqual(src, []int{3, 1, 2}) {
		t.Fatalf("Sort 不应修改原切片，当前为 %v", src)
	}
	if got := SortDesc(src); !reflect.DeepEqual(got, []int{3, 2, 1}) {
		t.Fatalf("SortDesc = %v，期望 [3 2 1]", got)
	}
	type item struct {
		name string
		age  int
	}
	items := []item{{"a", 3}, {"b", 1}, {"c", 2}}
	sorted := SortBy(items, func(x, y item) bool { return x.age < y.age })
	if !reflect.DeepEqual(sorted, []item{{"b", 1}, {"c", 2}, {"a", 3}}) {
		t.Fatalf("SortBy = %v", sorted)
	}
	shuffled := Shuffle(src)
	if len(shuffled) != len(src) {
		t.Fatalf("Shuffle 长度 = %d，期望 %d", len(shuffled), len(src))
	}
	if !SliceEqual(Sort(shuffled), Sort(src)) {
		t.Fatalf("Shuffle 结果元素与原始不一致: %v", shuffled)
	}
}

func TestArrPartitionMapGroup(t *testing.T) {
	matched, unmatched := Partition([]int{1, 2, 3, 4}, func(v int) bool { return v%2 == 0 })
	if !reflect.DeepEqual(matched, []int{2, 4}) || !reflect.DeepEqual(unmatched, []int{1, 3}) {
		t.Fatalf("Partition = %v, %v", matched, unmatched)
	}

	type user struct {
		id   int
		name string
	}
	users := []user{{1, "张三"}, {2, "李四"}}
	byID := ToMap(users, func(u user) int { return u.id })
	if byID[2].name != "李四" {
		t.Fatalf("ToMap 结果不正确: %v", byID)
	}

	grouped := GroupBy(users, func(u user) int { return u.id % 2 })
	if len(grouped[1]) != 1 || len(grouped[0]) != 1 {
		t.Fatalf("GroupBy 结果不正确: %v", grouped)
	}

	set := ToSet([]int{1, 1, 2})
	if len(set) != 2 {
		t.Fatalf("ToSet 长度 = %d，期望 2", len(set))
	}

	if got := Compact([]int{0, 1, 0, 2}); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("Compact = %v，期望 [1 2]", got)
	}
	if !SliceEqual(nil, []int{}) {
		t.Fatal("nil 与空切片应视为相等")
	}
	if SliceEqual([]int{1}, []int{1, 2}) {
		t.Fatal("长度不同的切片不应相等")
	}
}

func TestArrSubSliceAndJoin(t *testing.T) {
	src := []int{0, 1, 2, 3, 4}
	if got := SubSlice(src, 1, 3); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("SubSlice = %v，期望 [1 2]", got)
	}
	if got := SubSlice(src, -2, 100); !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
		t.Fatalf("SubSlice 越界 = %v", got)
	}
	if got := SubSlice(src, 3, 1); len(got) != 0 {
		t.Fatalf("start 大于 end 时应返回空切片，实际 %v", got)
	}

	if got := Join([]int{1, 2, 3}, ","); got != "1,2,3" {
		t.Fatalf("Join = %q，期望 %q", got, "1,2,3")
	}
	if got := Join([]string{"a", "b"}, "-"); got != "a-b" {
		t.Fatalf("Join 字符串 = %q", got)
	}
}

func TestArrRandAndPopShift(t *testing.T) {
	if _, ok := Rand([]int{}); ok {
		t.Fatal("空切片的 Rand 应返回 false")
	}
	if v, ok := Rand([]int{7}); !ok || v != 7 {
		t.Fatalf("单元素 Rand = %d, %v", v, ok)
	}

	if got := RandN([]int{1, 2, 3}, 2); len(got) != 2 {
		t.Fatalf("RandN 长度 = %d，期望 2", len(got))
	}
	if got := RandN([]int{1, 2}, 5); len(got) != 2 {
		t.Fatalf("n 超过长度时应返回全部元素，实际 %v", got)
	}
	if got := RandN([]int{1, 2}, 0); got != nil {
		t.Fatalf("n<=0 应返回 nil，实际 %v", got)
	}

	last, rest, ok := Pop([]int{1, 2, 3})
	if !ok || last != 3 || !reflect.DeepEqual(rest, []int{1, 2}) {
		t.Fatalf("Pop = %d, %v, %v", last, rest, ok)
	}
	if _, _, ok := Pop([]int{}); ok {
		t.Fatal("空切片的 Pop 应返回 false")
	}

	first, rest, ok := Shift([]int{1, 2, 3})
	if !ok || first != 1 || !reflect.DeepEqual(rest, []int{2, 3}) {
		t.Fatalf("Shift = %d, %v, %v", first, rest, ok)
	}
	if _, _, ok := Shift([]int{}); ok {
		t.Fatal("空切片的 Shift 应返回 false")
	}
}
