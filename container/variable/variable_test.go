package variable

import (
	"bytes"
	"fmt"
	"reflect"
	"testing"

	"github.com/black1552/go-utils/utils"
)

func TestNewAndVal(t *testing.T) {
	if got := New(nil).Val(); got != nil {
		t.Fatalf("New(nil).Val() = %v, want nil", got)
	}
	if got := New(42).Val(); got != 42 {
		t.Fatalf("New(42).Val() = %v, want 42", got)
	}
	if got := New("hello").Interface(); got != "hello" {
		t.Fatalf("New(\"hello\").Interface() = %v, want %q", got, "hello")
	}

	value := []int{1, 2}
	if got := New(value).Interface(); !reflect.DeepEqual(got, value) {
		t.Fatalf("New(%v).Interface() = %v, want %v", value, got, value)
	}
}

func TestString(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "hello", want: "hello"},
		{name: "int", value: 42, want: "42"},
		{name: "int64", value: int64(-7), want: "-7"},
		{name: "float64", value: 3.5, want: "3.5"},
		{name: "bool", value: true, want: "true"},
		{name: "bytes", value: []byte("abc"), want: "abc"},
		{name: "nil", value: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).String(); got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}

	// *Var 实现了 fmt.Stringer，fmt 包会调用 String 方法。
	if got := fmt.Sprint(New(42)); got != "42" {
		t.Fatalf("fmt.Sprint(New(42)) = %q, want %q", got, "42")
	}
}

func TestInt(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  int
	}{
		{name: "int", value: 42, want: 42},
		{name: "string", value: "42", want: 42},
		{name: "hex string", value: "0x1F", want: 31},
		{name: "float64", value: 42.9, want: 42},
		{name: "bool true", value: true, want: 1},
		{name: "bool false", value: false, want: 0},
		{name: "invalid string", value: "abc", want: 0},
		{name: "nil", value: nil, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Int(); got != tt.want {
				t.Fatalf("Int() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestInt64(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  int64
	}{
		{name: "int64", value: int64(1 << 40), want: 1 << 40},
		{name: "string", value: "1234567890123", want: 1234567890123},
		{name: "uint", value: uint(8), want: 8},
		{name: "bool", value: true, want: 1},
		{name: "nil", value: nil, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Int64(); got != tt.want {
				t.Fatalf("Int64() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestFloat64(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  float64
	}{
		{name: "float64", value: 3.14, want: 3.14},
		{name: "string", value: "2.5", want: 2.5},
		{name: "int", value: 3, want: 3},
		{name: "invalid string", value: "abc", want: 0},
		{name: "nil", value: nil, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Float64(); got != tt.want {
				t.Fatalf("Float64() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBool(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "bool true", value: true, want: true},
		{name: "string true", value: "true", want: true},
		{name: "string 1", value: "1", want: true},
		{name: "string off", value: "off", want: false},
		{name: "int 1", value: 1, want: true},
		{name: "int 0", value: 0, want: false},
		{name: "empty slice", value: []int{}, want: false},
		{name: "nil", value: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Bool(); got != tt.want {
				t.Fatalf("Bool() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBytes(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  []byte
	}{
		{name: "string", value: "abc", want: []byte("abc")},
		{name: "bytes", value: []byte("xyz"), want: []byte("xyz")},
		{name: "int", value: 42, want: []byte("42")},
		{name: "nil", value: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Bytes(); !bytes.Equal(got, tt.want) {
				t.Fatalf("Bytes() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStrings(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  []string
	}{
		{name: "mixed slice", value: []any{1, "a", true}, want: []string{"1", "a", "true"}},
		{name: "json array", value: `["a","b"]`, want: []string{"a", "b"}},
		{name: "single string", value: "abc", want: []string{"abc"}},
		{name: "empty string", value: "", want: []string{}},
		{name: "nil", value: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).Strings(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Strings() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestInterfaceSlice(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  []any
	}{
		{name: "any slice", value: []any{1, "a"}, want: []any{1, "a"}},
		{name: "int slice", value: []int{1, 2, 3}, want: []any{1, 2, 3}},
		{name: "single value", value: 42, want: []any{42}},
		{name: "nil", value: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).InterfaceSlice(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("InterfaceSlice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMap(t *testing.T) {
	if got, want := New(map[string]any{"a": 1}).Map(), map[string]any{"a": 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Map() = %v, want %v", got, want)
	}
	if got, want := New(map[string]int{"a": 1}).Map(), map[string]any{"a": 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Map() = %v, want %v", got, want)
	}

	type person struct {
		Name string `json:"name"`
	}
	if got, want := New(person{Name: "张三"}).Map(), map[string]any{"name": "张三"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Map() from struct = %v, want %v", got, want)
	}

	m := New(`{"a":1}`).Map()
	if len(m) != 1 || utils.ConvInt(m["a"]) != 1 {
		t.Fatalf("Map() from json = %v, want map with a=1", m)
	}

	if got := New("not json").Map(); got != nil {
		t.Fatalf("Map() from invalid string = %v, want nil", got)
	}
	if got := New(nil).Map(); got != nil {
		t.Fatalf("Map() from nil = %v, want nil", got)
	}
}

func TestIsNil(t *testing.T) {
	var nilInt *int
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "nil", value: nil, want: true},
		{name: "typed nil pointer", value: nilInt, want: true},
		{name: "nil slice", value: []int(nil), want: true},
		{name: "empty slice", value: []int{}, want: false},
		{name: "zero", value: 0, want: false},
		{name: "empty string", value: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).IsNil(); got != tt.want {
				t.Fatalf("IsNil() = %v, want %v", got, tt.want)
			}
		})
	}

	var v *Var
	if !v.IsNil() {
		t.Fatal("nil receiver IsNil() = false, want true")
	}
}

func TestIsEmpty(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  bool
	}{
		{name: "nil", value: nil, want: true},
		{name: "empty string", value: "", want: true},
		{name: "zero int", value: 0, want: true},
		{name: "false", value: false, want: true},
		{name: "empty slice", value: []int{}, want: true},
		{name: "empty map", value: map[string]int{}, want: true},
		{name: "empty struct", value: struct{}{}, want: true},
		{name: "string", value: "a", want: false},
		{name: "non-zero int", value: 1, want: false},
		{name: "non-empty slice", value: []int{1}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := New(tt.value).IsEmpty(); got != tt.want {
				t.Fatalf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}

	var v *Var
	if !v.IsEmpty() {
		t.Fatal("nil receiver IsEmpty() = false, want true")
	}
}

func TestNilReceiver(t *testing.T) {
	var v *Var

	if got := v.Val(); got != nil {
		t.Fatalf("nil receiver Val() = %v, want nil", got)
	}
	if got := v.Interface(); got != nil {
		t.Fatalf("nil receiver Interface() = %v, want nil", got)
	}
	if got := v.String(); got != "" {
		t.Fatalf("nil receiver String() = %q, want empty string", got)
	}
	if got := v.Int(); got != 0 {
		t.Fatalf("nil receiver Int() = %d, want 0", got)
	}
	if got := v.Int64(); got != 0 {
		t.Fatalf("nil receiver Int64() = %d, want 0", got)
	}
	if got := v.Float64(); got != 0 {
		t.Fatalf("nil receiver Float64() = %v, want 0", got)
	}
	if got := v.Bool(); got {
		t.Fatal("nil receiver Bool() = true, want false")
	}
	if got := v.Bytes(); got != nil {
		t.Fatalf("nil receiver Bytes() = %v, want nil", got)
	}
	if got := v.Strings(); got != nil {
		t.Fatalf("nil receiver Strings() = %v, want nil", got)
	}
	if got := v.InterfaceSlice(); got != nil {
		t.Fatalf("nil receiver InterfaceSlice() = %v, want nil", got)
	}
	if got := v.Map(); got != nil {
		t.Fatalf("nil receiver Map() = %v, want nil", got)
	}
	if !v.IsNil() {
		t.Fatal("nil receiver IsNil() = false, want true")
	}
	if !v.IsEmpty() {
		t.Fatal("nil receiver IsEmpty() = false, want true")
	}
}

func TestUtilsInterfaces(t *testing.T) {
	if !utils.IsNilValue(New(nil)) {
		t.Fatal("utils.IsNilValue(New(nil)) = false, want true")
	}
	if utils.IsNilValue(New(0)) {
		t.Fatal("utils.IsNilValue(New(0)) = true, want false")
	}
	if !utils.IsEmptyValue(New(0)) {
		t.Fatal("utils.IsEmptyValue(New(0)) = false, want true")
	}
	if !utils.IsEmptyValue(New([]int{})) {
		t.Fatal("utils.IsEmptyValue(New([]int{})) = false, want true")
	}
	if utils.IsEmptyValue(New("x")) {
		t.Fatal("utils.IsEmptyValue(New(\"x\")) = true, want false")
	}
}
