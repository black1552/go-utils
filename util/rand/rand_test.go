package rand

import (
	"strings"
	"testing"
)

func TestRandInt(t *testing.T) {
	if got := Int(5, 5); got != 5 {
		t.Errorf("Int(5, 5) = %d，期望 5", got)
	}
	for i := 0; i < 1000; i++ {
		if got := Int(1, 10); got < 1 || got > 10 {
			t.Fatalf("Int(1, 10) = %d，超出区间 [1, 10]", got)
		}
	}
	// min 大于 max 时应自动交换。
	for i := 0; i < 1000; i++ {
		if got := Int(10, 1); got < 1 || got > 10 {
			t.Fatalf("Int(10, 1) = %d，超出区间 [1, 10]", got)
		}
	}
	// 允许负数区间。
	for i := 0; i < 1000; i++ {
		if got := Int(-10, -1); got < -10 || got > -1 {
			t.Fatalf("Int(-10, -1) = %d，超出区间 [-10, -1]", got)
		}
	}
}

func TestRandIntN(t *testing.T) {
	if got := IntN(1); got != 0 {
		t.Errorf("IntN(1) = %d，期望 0", got)
	}
	if got := IntN(0); got != 0 {
		t.Errorf("IntN(0) = %d，期望 0", got)
	}
	if got := IntN(-5); got != 0 {
		t.Errorf("IntN(-5) = %d，期望 0", got)
	}
	for i := 0; i < 1000; i++ {
		if got := IntN(10); got < 0 || got >= 10 {
			t.Fatalf("IntN(10) = %d，超出区间 [0, 10)", got)
		}
	}
}

func TestRandString(t *testing.T) {
	if got := String(0); got != "" {
		t.Errorf("String(0) = %q，期望空字符串", got)
	}
	if got := String(-1); got != "" {
		t.Errorf("String(-1) = %q，期望空字符串", got)
	}
	for _, n := range []int{1, 8, 16, 64} {
		got := String(n)
		if len(got) != n {
			t.Fatalf("String(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
		for _, c := range got {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
				t.Fatalf("String(%d) 包含非法字符 %q", n, c)
			}
		}
	}
}

func TestRandStringUpper(t *testing.T) {
	if got := StringUpper(0); got != "" {
		t.Errorf("StringUpper(0) = %q，期望空字符串", got)
	}
	if got := StringUpper(-1); got != "" {
		t.Errorf("StringUpper(-1) = %q，期望空字符串", got)
	}
	for _, n := range []int{1, 8, 16, 64} {
		got := StringUpper(n)
		if len(got) != n {
			t.Fatalf("StringUpper(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
		for _, c := range got {
			if !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
				t.Fatalf("StringUpper(%d) 包含非法字符 %q", n, c)
			}
		}
	}
}

func TestRandBytes(t *testing.T) {
	if got := Bytes(0); got != nil {
		t.Errorf("Bytes(0) = %v，期望 nil", got)
	}
	if got := Bytes(-1); got != nil {
		t.Errorf("Bytes(-1) = %v，期望 nil", got)
	}
	for _, n := range []int{1, 16, 64} {
		if got := Bytes(n); len(got) != n {
			t.Fatalf("Bytes(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
	}
}

func TestRandPerm(t *testing.T) {
	for _, n := range []int{1, 2, 10, 100} {
		perm := Perm(n)
		if len(perm) != n {
			t.Fatalf("Perm(%d) 长度 = %d，期望 %d", n, len(perm), n)
		}
		seen := make([]bool, n)
		for _, value := range perm {
			if value < 0 || value >= n {
				t.Fatalf("Perm(%d) 存在越界元素 %d", n, value)
			}
			if seen[value] {
				t.Fatalf("Perm(%d) 存在重复元素 %d", n, value)
			}
			seen[value] = true
		}
	}

	if got := Perm(0); got == nil || len(got) != 0 {
		t.Errorf("Perm(0) = %v，期望非 nil 的空切片", got)
	}
	if got := Perm(-1); got == nil || len(got) != 0 {
		t.Errorf("Perm(-1) = %v，期望非 nil 的空切片", got)
	}
}
