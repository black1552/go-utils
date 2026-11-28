package tree

import (
	"slices"
	"testing"
)

// buildTree 按给定顺序插入键，值统一为 key*10，用于构造测试树。
func buildTree(keys ...int) *Tree[int, int] {
	tree := New[int, int]()
	for _, key := range keys {
		tree.Set(key, key*10)
	}
	return tree
}

func TestTreeSetGet(t *testing.T) {
	tree := New[int, string]()
	if got := tree.Size(); got != 0 {
		t.Fatalf("Size() = %d, want 0", got)
	}

	tree.Set(2, "b")
	tree.Set(1, "a")
	tree.Set(3, "c")

	if got := tree.Size(); got != 3 {
		t.Fatalf("Size() = %d, want 3", got)
	}
	if got, ok := tree.Get(2); !ok || got != "b" {
		t.Fatalf("Get(2) = (%q, %v), want (\"b\", true)", got, ok)
	}
	if got, ok := tree.Get(0); ok || got != "" {
		t.Fatalf("Get(0) = (%q, %v), want (\"\", false)", got, ok)
	}
	if got, ok := tree.Get(4); ok || got != "" {
		t.Fatalf("Get(4) = (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestTreeSetOverwrites(t *testing.T) {
	tree := buildTree(2, 1, 3)

	tree.Set(2, 99)
	if got := tree.Size(); got != 3 {
		t.Fatalf("Size() after overwrite = %d, want 3", got)
	}
	if got, ok := tree.Get(2); !ok || got != 99 {
		t.Fatalf("Get(2) after overwrite = (%d, %v), want (99, true)", got, ok)
	}
	if got, want := tree.Keys(), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("Keys() after overwrite = %v, want %v", got, want)
	}

	// 覆盖根节点不应改变树结构。
	tree.Set(2, 100)
	if got, ok := tree.Get(2); !ok || got != 100 {
		t.Fatalf("Get(2) after second overwrite = (%d, %v), want (100, true)", got, ok)
	}
}

func TestTreeRemoveLeaf(t *testing.T) {
	tree := buildTree(2, 1, 3)

	if !tree.Remove(1) {
		t.Fatal("Remove(1) = false, want true")
	}
	if tree.Contains(1) {
		t.Fatal("Contains(1) after Remove = true, want false")
	}
	if got, want := tree.Keys(), []int{2, 3}; !slices.Equal(got, want) {
		t.Fatalf("Keys() after removing leaf = %v, want %v", got, want)
	}
	if got := tree.Size(); got != 2 {
		t.Fatalf("Size() after removing leaf = %d, want 2", got)
	}

	// 删除叶节点后其余映射仍然可用。
	if got, ok := tree.Get(3); !ok || got != 30 {
		t.Fatalf("Get(3) after removing leaf = (%d, %v), want (30, true)", got, ok)
	}
}

func TestTreeRemoveSingleChild(t *testing.T) {
	t.Run("left child", func(t *testing.T) {
		tree := buildTree(2, 1, 3, 0)
		if !tree.Remove(1) {
			t.Fatal("Remove(1) = false, want true")
		}
		if got, want := tree.Keys(), []int{0, 2, 3}; !slices.Equal(got, want) {
			t.Fatalf("Keys() after removing one-child node = %v, want %v", got, want)
		}
		if got, ok := tree.Get(0); !ok || got != 0 {
			t.Fatalf("Get(0) = (%d, %v), want (0, true)", got, ok)
		}
	})

	t.Run("right child", func(t *testing.T) {
		tree := buildTree(2, 1, 3, 4)
		if !tree.Remove(3) {
			t.Fatal("Remove(3) = false, want true")
		}
		if got, want := tree.Keys(), []int{1, 2, 4}; !slices.Equal(got, want) {
			t.Fatalf("Keys() after removing one-child node = %v, want %v", got, want)
		}
		if got, ok := tree.Get(4); !ok || got != 40 {
			t.Fatalf("Get(4) = (%d, %v), want (40, true)", got, ok)
		}
	})

	t.Run("root with single child", func(t *testing.T) {
		for _, keys := range [][]int{{2, 1}, {1, 2}} {
			tree := buildTree(keys...)
			root := keys[0]
			if !tree.Remove(root) {
				t.Fatalf("Remove(%d) = false, want true", root)
			}
			if got := tree.Size(); got != 1 {
				t.Fatalf("Size() after removing root = %d, want 1", got)
			}
			if tree.Contains(root) {
				t.Fatalf("Contains(%d) after Remove = true, want false", root)
			}
			if got, want := tree.Keys(), []int{keys[1]}; !slices.Equal(got, want) {
				t.Fatalf("Keys() after removing root = %v, want %v", got, want)
			}
		}
	})
}

func TestTreeRemoveTwoChildren(t *testing.T) {
	t.Run("successor deeper in right subtree", func(t *testing.T) {
		tree := buildTree(5, 3, 7, 2, 4, 6, 8)

		if !tree.Remove(5) {
			t.Fatal("Remove(5) = false, want true")
		}
		if got, want := tree.Keys(), []int{2, 3, 4, 6, 7, 8}; !slices.Equal(got, want) {
			t.Fatalf("Keys() after removing two-child root = %v, want %v", got, want)
		}
		if got, ok := tree.Get(6); !ok || got != 60 {
			t.Fatalf("Get(6) after removing two-child root = (%d, %v), want (60, true)", got, ok)
		}
		if got := tree.Size(); got != 6 {
			t.Fatalf("Size() after removing two-child root = %d, want 6", got)
		}
	})

	t.Run("successor is direct right child", func(t *testing.T) {
		tree := buildTree(5, 3, 7, 8)

		if !tree.Remove(5) {
			t.Fatal("Remove(5) = false, want true")
		}
		if got, want := tree.Keys(), []int{3, 7, 8}; !slices.Equal(got, want) {
			t.Fatalf("Keys() after removing two-child root = %v, want %v", got, want)
		}
		if got, ok := tree.Get(7); !ok || got != 70 {
			t.Fatalf("Get(7) = (%d, %v), want (70, true)", got, ok)
		}
	})

	t.Run("inner two-child node", func(t *testing.T) {
		tree := buildTree(5, 3, 7, 2, 4, 6, 8)

		if !tree.Remove(3) {
			t.Fatal("Remove(3) = false, want true")
		}
		if got, want := tree.Keys(), []int{2, 4, 5, 6, 7, 8}; !slices.Equal(got, want) {
			t.Fatalf("Keys() after removing inner two-child node = %v, want %v", got, want)
		}
		if got, ok := tree.Get(4); !ok || got != 40 {
			t.Fatalf("Get(4) = (%d, %v), want (40, true)", got, ok)
		}
	})
}

func TestTreeRemoveMissing(t *testing.T) {
	tree := buildTree(2, 1, 3)

	if tree.Remove(4) {
		t.Fatal("Remove(4) = true, want false")
	}
	if tree.Remove(0) {
		t.Fatal("Remove(0) = true, want false")
	}
	if got := tree.Size(); got != 3 {
		t.Fatalf("Size() after removing missing keys = %d, want 3", got)
	}
	if got, want := tree.Keys(), []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("Keys() after removing missing keys = %v, want %v", got, want)
	}

	for _, key := range []int{2, 1, 3} {
		if !tree.Remove(key) {
			t.Fatalf("Remove(%d) = false, want true", key)
		}
	}
	if got := tree.Size(); got != 0 {
		t.Fatalf("Size() after removing all keys = %d, want 0", got)
	}
	if got := tree.Keys(); len(got) != 0 {
		t.Fatalf("Keys() after removing all keys = %v, want empty", got)
	}
	if tree.Remove(2) {
		t.Fatal("Remove(2) on empty tree = true, want false")
	}
}

func TestTreeKeysValuesAscending(t *testing.T) {
	tree := New[int, string]()
	for _, key := range []int{5, 3, 8, 1, 4, 7, 9, 2, 6} {
		tree.Set(key, "v"+string(rune('0'+key)))
	}

	wantKeys := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	wantValues := []string{"v1", "v2", "v3", "v4", "v5", "v6", "v7", "v8", "v9"}
	if got := tree.Keys(); !slices.Equal(got, wantKeys) {
		t.Fatalf("Keys() = %v, want %v", got, wantKeys)
	}
	if got := tree.Values(); !slices.Equal(got, wantValues) {
		t.Fatalf("Values() = %v, want %v", got, wantValues)
	}

	// 返回的切片是副本，修改它不应影响 Tree。
	keys := tree.Keys()
	keys[0] = 100
	values := tree.Values()
	values[0] = "changed"
	if got := tree.Keys(); !slices.Equal(got, wantKeys) {
		t.Fatalf("Keys() after mutating returned slice = %v, want %v", got, wantKeys)
	}
	if got := tree.Values(); !slices.Equal(got, wantValues) {
		t.Fatalf("Values() after mutating returned slice = %v, want %v", got, wantValues)
	}
}

func TestTreeRange(t *testing.T) {
	tree := New[int, int]()
	for _, key := range []int{4, 2, 5, 1, 3} {
		tree.Set(key, key*10)
	}

	var keys []int
	var values []int
	tree.Range(func(key, value int) bool {
		keys = append(keys, key)
		values = append(values, value)
		return true
	})

	if want := []int{1, 2, 3, 4, 5}; !slices.Equal(keys, want) {
		t.Fatalf("Range keys = %v, want %v", keys, want)
	}
	if want := []int{10, 20, 30, 40, 50}; !slices.Equal(values, want) {
		t.Fatalf("Range values = %v, want %v", values, want)
	}
}

func TestTreeRangeEarlyStop(t *testing.T) {
	tree := buildTree(1, 2, 3, 4, 5)

	var keys []int
	tree.Range(func(key, value int) bool {
		keys = append(keys, key)
		return key < 3
	})
	if want := []int{1, 2, 3}; !slices.Equal(keys, want) {
		t.Fatalf("Range with early stop = %v, want %v", keys, want)
	}

	var visited int
	tree.Range(func(key, value int) bool {
		visited++
		return false
	})
	if visited != 1 {
		t.Fatalf("Range stopping at first key visited %d keys, want 1", visited)
	}

	tree.Clear()
	visited = 0
	tree.Range(func(key, value int) bool {
		visited++
		return true
	})
	if visited != 0 {
		t.Fatalf("Range on empty tree visited %d keys, want 0", visited)
	}
}

func TestTreeSizeAndClear(t *testing.T) {
	tree := buildTree(3, 1, 2)
	if got := tree.Size(); got != 3 {
		t.Fatalf("Size() = %d, want 3", got)
	}

	tree.Clear()
	if got := tree.Size(); got != 0 {
		t.Fatalf("Size() after Clear = %d, want 0", got)
	}
	if got := tree.Keys(); len(got) != 0 {
		t.Fatalf("Keys() after Clear = %v, want empty", got)
	}
	if got := tree.Values(); len(got) != 0 {
		t.Fatalf("Values() after Clear = %v, want empty", got)
	}
	if tree.Contains(1) {
		t.Fatal("Contains(1) after Clear = true, want false")
	}
	if got, ok := tree.Get(1); ok || got != 0 {
		t.Fatalf("Get(1) after Clear = (%d, %v), want (0, false)", got, ok)
	}

	// Clear 之后仍然可以继续使用。
	tree.Set(10, 100)
	tree.Set(9, 90)
	if got := tree.Size(); got != 2 {
		t.Fatalf("Size() after reuse = %d, want 2", got)
	}
	if got, want := tree.Keys(), []int{9, 10}; !slices.Equal(got, want) {
		t.Fatalf("Keys() after reuse = %v, want %v", got, want)
	}
}

func TestTreeZeroValueKey(t *testing.T) {
	tree := New[int, string]()
	tree.Set(0, "zero")
	tree.Set(-1, "neg")
	tree.Set(1, "pos")

	if got, ok := tree.Get(0); !ok || got != "zero" {
		t.Fatalf("Get(0) = (%q, %v), want (\"zero\", true)", got, ok)
	}
	if !tree.Contains(0) {
		t.Fatal("Contains(0) = false, want true")
	}
	if got, want := tree.Keys(), []int{-1, 0, 1}; !slices.Equal(got, want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	if !tree.Remove(0) {
		t.Fatal("Remove(0) = false, want true")
	}
	if tree.Contains(0) {
		t.Fatal("Contains(0) after Remove = true, want false")
	}
	if got := tree.Size(); got != 2 {
		t.Fatalf("Size() after removing zero key = %d, want 2", got)
	}

	// 字符串零值键 "" 同样可以正常存取。
	strTree := New[string, int]()
	strTree.Set("", 0)
	strTree.Set("a", 1)
	if got, ok := strTree.Get(""); !ok || got != 0 {
		t.Fatalf("Get(\"\") = (%d, %v), want (0, true)", got, ok)
	}
	if got, want := strTree.Keys(), []string{"", "a"}; !slices.Equal(got, want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
}

func TestTreeZeroValueUnusable(t *testing.T) {
	var tree Tree[int, int]
	defer func() {
		if recover() == nil {
			t.Fatal("零值 Tree 上调用 Set 未 panic，want panic")
		}
	}()
	tree.Set(1, 1)
}

func TestTreeManyOperations(t *testing.T) {
	const n = 200

	tree := New[int, int]()
	for i := 0; i < n; i++ {
		// 37 与 200 互质，因此 (i*37+11)%200 是 0..199 的一个排列。
		key := (i*37 + 11) % n
		tree.Set(key, key*10)
	}

	if got := tree.Size(); got != n {
		t.Fatalf("Size() = %d, want %d", got, n)
	}

	wantKeys := make([]int, 0, n)
	wantValues := make([]int, 0, n)
	for key := 0; key < n; key++ {
		wantKeys = append(wantKeys, key)
		wantValues = append(wantValues, key*10)
	}
	if got := tree.Keys(); !slices.Equal(got, wantKeys) {
		t.Fatalf("Keys() length or order mismatch: got len %d, want len %d", len(got), len(wantKeys))
	}
	if got := tree.Values(); !slices.Equal(got, wantValues) {
		t.Fatalf("Values() length or order mismatch: got len %d, want len %d", len(got), len(wantValues))
	}

	// 删除全部偶数键，校验剩余键仍按升序排列且值正确。
	for key := 0; key < n; key += 2 {
		if !tree.Remove(key) {
			t.Fatalf("Remove(%d) = false, want true", key)
		}
	}
	if got := tree.Size(); got != n/2 {
		t.Fatalf("Size() after removals = %d, want %d", got, n/2)
	}

	wantKeys = wantKeys[:0]
	for key := 1; key < n; key += 2 {
		wantKeys = append(wantKeys, key)
		if got, ok := tree.Get(key); !ok || got != key*10 {
			t.Fatalf("Get(%d) = (%d, %v), want (%d, true)", key, got, ok, key*10)
		}
	}
	if got := tree.Keys(); !slices.Equal(got, wantKeys) {
		t.Fatalf("Keys() after removals length or order mismatch: got len %d, want len %d", len(got), len(wantKeys))
	}

	var count int
	tree.Range(func(key, value int) bool {
		if key%2 == 0 {
			t.Fatalf("Range visited removed key %d", key)
		}
		count++
		return true
	})
	if count != n/2 {
		t.Fatalf("Range visited %d keys, want %d", count, n/2)
	}
}
