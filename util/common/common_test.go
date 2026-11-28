package common

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil", nil, true},
		{"空字符串", "", true},
		{"非空字符串", "张三", false},
		{"零值整数", 0, true},
		{"非零整数", 1, false},
		{"false", false, true},
		{"true", true, false},
		{"空切片", []int{}, true},
		{"非空切片", []int{0}, false},
		{"空 map", map[string]int{}, true},
		{"零值结构体", struct{}{}, true},
		{"非 nil 指针", &struct{}{}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsEmpty(c.value); got != c.want {
				t.Errorf("IsEmpty(%#v) = %v，期望 %v", c.value, got, c.want)
			}
		})
	}
}

func TestIsNil(t *testing.T) {
	var nilPtr *int
	var nilSlice []int
	var nilMap map[string]int
	var nilChan chan int
	var nilFunc func()
	value := 1

	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil 字面量", nil, true},
		{"nil 指针", nilPtr, true},
		{"nil 切片", nilSlice, true},
		{"nil map", nilMap, true},
		{"nil 通道", nilChan, true},
		{"nil 函数", nilFunc, true},
		{"空切片", []int{}, false},
		{"空 map", map[string]int{}, false},
		{"空字符串", "", false},
		{"零值整数", 0, false},
		{"非 nil 指针", &value, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IsNil(c.value); got != c.want {
				t.Errorf("IsNil(%#v) = %v，期望 %v", c.value, got, c.want)
			}
		})
	}
}

func TestTry(t *testing.T) {
	t.Run("正常执行返回 nil", func(t *testing.T) {
		called := false
		err := Try(func() { called = true })
		if err != nil {
			t.Errorf("Try() = %v，期望 nil", err)
		}
		if !called {
			t.Error("Try() 未执行传入的函数")
		}
	})

	t.Run("panic 字符串转为 error", func(t *testing.T) {
		err := Try(func() { panic("出错了") })
		if err == nil {
			t.Fatal("Try() = nil，期望捕获 panic 并返回 error")
		}
		if !strings.Contains(err.Error(), "出错了") {
			t.Errorf("Try() = %q，期望包含 panic 内容", err.Error())
		}
		if !strings.Contains(err.Error(), "panic") {
			t.Errorf("Try() = %q，期望包含 panic 前缀", err.Error())
		}
	})

	t.Run("panic error 可用 errors.Is 追溯", func(t *testing.T) {
		sentinel := errors.New("底层错误")
		err := Try(func() { panic(sentinel) })
		if !errors.Is(err, sentinel) {
			t.Errorf("Try() = %v，期望可通过 errors.Is 追溯原始 error", err)
		}
	})

	t.Run("nil 函数同样被捕获", func(t *testing.T) {
		if err := Try(nil); err == nil {
			t.Error("Try(nil) = nil，期望返回 error")
		}
	})
}

func TestTryCatch(t *testing.T) {
	t.Run("正常执行不调用 catch", func(t *testing.T) {
		called := false
		caught := false
		TryCatch(
			func() { called = true },
			func(error) { caught = true },
		)
		if !called {
			t.Error("TryCatch() 未执行传入的函数")
		}
		if caught {
			t.Error("正常执行时不应调用 catch")
		}
	})

	t.Run("panic 时调用 catch", func(t *testing.T) {
		var got error
		count := 0
		TryCatch(
			func() { panic("出错了") },
			func(err error) {
				count++
				got = err
			},
		)
		if count != 1 {
			t.Errorf("catch 调用次数 = %d，期望 1", count)
		}
		if got == nil || !strings.Contains(got.Error(), "出错了") {
			t.Errorf("catch 收到 error = %v，期望包含 panic 内容", got)
		}
	})

	t.Run("catch 为 nil 时忽略 panic", func(t *testing.T) {
		TryCatch(func() { panic("出错了") }, nil)
	})
}

func TestDefault(t *testing.T) {
	type user struct {
		Name string
	}
	number := 1
	cases := []struct {
		name string
		got  any
		want any
	}{
		{"零值整数", Default(0, 5), 5},
		{"非零整数", Default(3, 5), 3},
		{"空字符串", Default("", "默认值"), "默认值"},
		{"非空字符串", Default("张三", "默认值"), "张三"},
		{"false 是零值", Default(false, true), true},
		{"零值结构体", Default(user{}, user{Name: "默认值"}), user{Name: "默认值"}},
		{"非零结构体", Default(user{Name: "张三"}, user{Name: "默认值"}), user{Name: "张三"}},
		{"nil 切片", Default([]int(nil), []int{1}), []int{1}},
		{"非 nil 空切片不是零值", Default([]int{}, []int{1}), []int{}},
		{"nil 指针", Default((*int)(nil), &number), &number},
		{"非 nil 指针不是零值", Default(&number, (*int)(nil)), &number},
		{"nil 接口", Default[any](nil, "默认值"), "默认值"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Errorf("Default() = %#v，期望 %#v", c.got, c.want)
			}
		})
	}
}
