package utils

import (
	"strings"
	"testing"
)

func TestRandInt(t *testing.T) {
	if got := RandInt(5, 5); got != 5 {
		t.Errorf("RandInt(5, 5) = %d，期望 5", got)
	}
	for i := 0; i < 1000; i++ {
		if got := RandInt(1, 10); got < 1 || got > 10 {
			t.Fatalf("RandInt(1, 10) = %d，超出区间 [1, 10]", got)
		}
	}
	// min 大于 max 时应自动交换。
	for i := 0; i < 1000; i++ {
		if got := RandInt(10, 1); got < 1 || got > 10 {
			t.Fatalf("RandInt(10, 1) = %d，超出区间 [1, 10]", got)
		}
	}
	// 允许负数区间。
	for i := 0; i < 1000; i++ {
		if got := RandInt(-10, -1); got < -10 || got > -1 {
			t.Fatalf("RandInt(-10, -1) = %d，超出区间 [-10, -1]", got)
		}
	}
}

func TestRandIntN(t *testing.T) {
	if got := RandIntN(1); got != 0 {
		t.Errorf("RandIntN(1) = %d，期望 0", got)
	}
	if got := RandIntN(0); got != 0 {
		t.Errorf("RandIntN(0) = %d，期望 0", got)
	}
	if got := RandIntN(-5); got != 0 {
		t.Errorf("RandIntN(-5) = %d，期望 0", got)
	}
	for i := 0; i < 1000; i++ {
		if got := RandIntN(10); got < 0 || got >= 10 {
			t.Fatalf("RandIntN(10) = %d，超出区间 [0, 10)", got)
		}
	}
}

func TestRandString(t *testing.T) {
	if got := RandString(0); got != "" {
		t.Errorf("RandString(0) = %q，期望空字符串", got)
	}
	if got := RandString(-1); got != "" {
		t.Errorf("RandString(-1) = %q，期望空字符串", got)
	}
	for _, n := range []int{1, 8, 16, 64} {
		got := RandString(n)
		if len(got) != n {
			t.Fatalf("RandString(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
		for _, c := range got {
			if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
				t.Fatalf("RandString(%d) 包含非法字符 %q", n, c)
			}
		}
	}
}

func TestRandStringUpper(t *testing.T) {
	if got := RandStringUpper(0); got != "" {
		t.Errorf("RandStringUpper(0) = %q，期望空字符串", got)
	}
	if got := RandStringUpper(-1); got != "" {
		t.Errorf("RandStringUpper(-1) = %q，期望空字符串", got)
	}
	for _, n := range []int{1, 8, 16, 64} {
		got := RandStringUpper(n)
		if len(got) != n {
			t.Fatalf("RandStringUpper(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
		for _, c := range got {
			if !strings.ContainsRune("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
				t.Fatalf("RandStringUpper(%d) 包含非法字符 %q", n, c)
			}
		}
	}
}

func TestRandBytes(t *testing.T) {
	if got := RandBytes(0); got != nil {
		t.Errorf("RandBytes(0) = %v，期望 nil", got)
	}
	if got := RandBytes(-1); got != nil {
		t.Errorf("RandBytes(-1) = %v，期望 nil", got)
	}
	for _, n := range []int{1, 16, 64} {
		if got := RandBytes(n); len(got) != n {
			t.Fatalf("RandBytes(%d) 长度 = %d，期望 %d", n, len(got), n)
		}
	}
}

func TestRandPerm(t *testing.T) {
	for _, n := range []int{1, 2, 10, 100} {
		perm := RandPerm(n)
		if len(perm) != n {
			t.Fatalf("RandPerm(%d) 长度 = %d，期望 %d", n, len(perm), n)
		}
		seen := make([]bool, n)
		for _, value := range perm {
			if value < 0 || value >= n {
				t.Fatalf("RandPerm(%d) 存在越界元素 %d", n, value)
			}
			if seen[value] {
				t.Fatalf("RandPerm(%d) 存在重复元素 %d", n, value)
			}
			seen[value] = true
		}
	}

	if got := RandPerm(0); got == nil || len(got) != 0 {
		t.Errorf("RandPerm(0) = %v，期望非 nil 的空切片", got)
	}
	if got := RandPerm(-1); got == nil || len(got) != 0 {
		t.Errorf("RandPerm(-1) = %v，期望非 nil 的空切片", got)
	}
}
