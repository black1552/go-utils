// Package tree 提供基于二分搜索树的泛型有序映射。
//
// 映射中的键按升序遍历；底层结构不使用任何第三方依赖，仅依赖标准库。
package tree

import "cmp"

// Tree 是键类型为 K、值类型为 V 的二叉搜索树映射。
//
// Tree 的零值不可用：必须通过 New 创建，零值上的任何操作都会 panic。
// Tree 不是并发安全的：多个协程同时读写同一棵 Tree 时，需要调用方自行加锁。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
type Tree[K cmp.Ordered, V any] struct {
	root  *node[K, V]
	size  int
	ready bool
}

// node 是二叉搜索树中的节点。
type node[K cmp.Ordered, V any] struct {
	key         K
	value       V
	left, right *node[K, V]
}

// New 创建并返回一棵空的二叉搜索树。
//
// 示例：
//
//	t := tree.New[int, string]()
func New[K cmp.Ordered, V any]() *Tree[K, V] {
	return &Tree[K, V]{ready: true}
}

// check 校验接收者已通过 New 初始化。
func (t *Tree[K, V]) check() {
	if t == nil || !t.ready {
		panic("tree: 零值 Tree 不可用，请使用 tree.New 创建")
	}
}

// Set 将键 key 的值设置为 value；键已存在时覆盖旧值，并保持元素数量不变。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
func (t *Tree[K, V]) Set(key K, value V) {
	t.check()

	if t.root == nil {
		t.root = &node[K, V]{key: key, value: value}
		t.size++
		return
	}

	for cur := t.root; ; {
		switch {
		case key < cur.key:
			if cur.left == nil {
				cur.left = &node[K, V]{key: key, value: value}
				t.size++
				return
			}
			cur = cur.left
		case key > cur.key:
			if cur.right == nil {
				cur.right = &node[K, V]{key: key, value: value}
				t.size++
				return
			}
			cur = cur.right
		default:
			cur.value = value
			return
		}
	}
}

// Get 返回键 key 对应的值，并报告该键是否存在。
// 键不存在时返回 V 的零值和 false。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	v, ok := t.Get(1)
func (t *Tree[K, V]) Get(key K) (V, bool) {
	t.check()

	for cur := t.root; cur != nil; {
		switch {
		case key < cur.key:
			cur = cur.left
		case key > cur.key:
			cur = cur.right
		default:
			return cur.value, true
		}
	}

	var zero V
	return zero, false
}

// Contains 报告键 key 是否存在于 Tree 中。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	ok := t.Contains(1)
func (t *Tree[K, V]) Contains(key K) bool {
	_, ok := t.Get(key)
	return ok
}

// Remove 删除键 key 及其对应的值，并报告该键是否存在。
// 键不存在时 Tree 保持不变并返回 false。
//
// 删除按被删节点的子节点数量分别处理：叶子节点直接摘除；只有一个子节点的节点
// 由该子节点替代；有两个子节点的节点先由右子树中的最小节点（中序后继）覆盖，
// 再摘除该后继节点。三种情况都保持键的升序性质。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	ok := t.Remove(1)
func (t *Tree[K, V]) Remove(key K) bool {
	t.check()

	link := &t.root
	var cur *node[K, V]
	for {
		cur = *link
		if cur == nil {
			return false
		}
		if key < cur.key {
			link = &cur.left
			continue
		}
		if key > cur.key {
			link = &cur.right
			continue
		}
		break
	}

	switch {
	case cur.left != nil && cur.right != nil:
		// 双子节点：用中序后继的键值覆盖当前节点，再摘除后继节点。
		succLink := &cur.right
		for (*succLink).left != nil {
			succLink = &(*succLink).left
		}
		succ := *succLink
		cur.key = succ.key
		cur.value = succ.value
		*succLink = succ.right
	case cur.left != nil:
		// 只有左子节点：由左子节点替代。
		*link = cur.left
	case cur.right != nil:
		// 只有右子节点：由右子节点替代。
		*link = cur.right
	default:
		// 叶子节点：直接摘除。
		*link = nil
	}

	t.size--
	return true
}

// Size 返回 Tree 中键值对的数量。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	n := t.Size()
func (t *Tree[K, V]) Size() int {
	t.check()
	return t.size
}

// Keys 按升序返回 Tree 中全部键的切片副本。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(2, "b")
//	t.Set(1, "a")
//	keys := t.Keys()
func (t *Tree[K, V]) Keys() []K {
	t.check()

	keys := make([]K, 0, t.size)
	t.walk(func(key K, _ V) bool {
		keys = append(keys, key)
		return true
	})
	return keys
}

// Values 按与 Keys 相同的升序返回 Tree 中全部值的切片副本。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(2, "b")
//	t.Set(1, "a")
//	values := t.Values()
func (t *Tree[K, V]) Values() []V {
	t.check()

	values := make([]V, 0, t.size)
	t.walk(func(_ K, value V) bool {
		values = append(values, value)
		return true
	})
	return values
}

// Range 按键的升序依次调用 f；f 返回 false 时立即停止遍历。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	t.Range(func(key int, value string) bool {
//		return true
//	})
func (t *Tree[K, V]) Range(f func(key K, value V) bool) {
	t.check()
	t.walk(f)
}

// Clear 移除 Tree 中的全部键值对，使其变为空树。
//
// 示例：
//
//	t := tree.New[int, string]()
//	t.Set(1, "a")
//	t.Clear()
func (t *Tree[K, V]) Clear() {
	t.check()

	t.root = nil
	t.size = 0
}

// walk 以中序遍历（键升序）访问全部节点；f 返回 false 时提前停止。
func (t *Tree[K, V]) walk(f func(key K, value V) bool) {
	stack := make([]*node[K, V], 0, 8)
	for cur := t.root; cur != nil || len(stack) > 0; {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.left
		}

		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if !f(cur.key, cur.value) {
			return
		}
		cur = cur.right
	}
}
