package utils

import (
	"reflect"
	"testing"
	"time"
)

type emptyTestInner struct {
	Value int
}

type emptyTestOuter struct {
	Name  string
	Inner emptyTestInner
	Tags  []string
}

type customEmpty struct {
	empty bool
}

func (c customEmpty) IsEmpty() bool {
	return c.empty
}

type customNil struct{}

func (customNil) IsNil() bool {
	return true
}

func TestIsNilValue(t *testing.T) {
	var nilAny any
	var nilPtr *int
	var nilSlice []int
	var nilMap map[string]int
	var nilChan chan int
	var nilFunc func()

	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil 字面量", nil, true},
		{"nil any 变量", nilAny, true},
		{"nil 指针", nilPtr, true},
		{"nil 切片", nilSlice, true},
		{"nil map", nilMap, true},
		{"nil 通道", nilChan, true},
		{"nil 函数", nilFunc, true},
		{"空切片", []int{}, false},
		{"空 map", map[string]int{}, false},
		{"空字符串", "", false},
		{"零值整数", 0, false},
		{"结构体", struct{}{}, false},
		{"reflect 无效值", reflect.Value{}, true},
		{"自定义 IsNil", customNil{}, true},
	}
	for _, c := range cases {
		if got := IsNilValue(c.value); got != c.want {
			t.Errorf("%s: IsNilValue(%#v) = %v，期望 %v", c.name, c.value, got, c.want)
		}
	}
}

func TestIsEmptyValue(t *testing.T) {
	zeroInt := 0
	zeroStruct := struct{}{}
	zeroTime := time.Time{}
	now := time.Now()

	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil 字面量", nil, true},
		{"nil 指针", (*int)(nil), true},
		{"nil 切片", []int(nil), true},
		{"空字符串", "", true},
		{"false", false, true},
		{"零值整数", 0, true},
		{"零值浮点", 0.0, true},
		{"零值复数", complex(0, 0), true},
		{"零值 uintptr", uintptr(0), true},
		{"空切片", []int{}, true},
		{"空 map", map[string]int{}, true},
		{"空通道", make(chan int), true},
		{"零值数组", [2]int{}, true},
		{"零值结构体", zeroStruct, true},
		{"零值时间", zeroTime, true},
		{"零值嵌套结构体", emptyTestOuter{}, true},
		{"reflect 无效值", reflect.Value{}, true},
		{"reflect 零值", reflect.ValueOf(0), true},
		{"非空字符串", "a", false},
		{"true", true, false},
		{"非零整数", 1, false},
		{"非空切片", []int{0}, false},
		{"非空 map", map[string]int{"a": 0}, false},
		{"非零数组", [2]int{0, 1}, false},
		{"非零时间", now, false},
		{"部分字段非空的结构体", emptyTestOuter{Name: "x"}, false},
		{"指向零值的指针", &zeroInt, false},
		{"指向零值结构体的指针", &zeroStruct, false},
		{"自定义 IsEmpty 为 true", customEmpty{empty: true}, true},
		{"自定义 IsEmpty 为 false", customEmpty{empty: false}, false},
	}
	for _, c := range cases {
		if got := IsEmptyValue(c.value); got != c.want {
			t.Errorf("%s: IsEmptyValue(%#v) = %v，期望 %v", c.name, c.value, got, c.want)
		}
	}
}

func TestIsEmptyValueNestedStruct(t *testing.T) {
	// 嵌套结构体逐层判断：内层非空则整体非空。
	outer := emptyTestOuter{Inner: emptyTestInner{Value: 1}}
	if IsEmptyValue(outer) {
		t.Error("内层结构体非空时，IsEmptyValue 应返回 false")
	}
	// nil 切片字段视为空。
	if !IsEmptyValue(emptyTestOuter{Tags: nil}) {
		t.Error("所有字段均为空时，IsEmptyValue 应返回 true")
	}
}
