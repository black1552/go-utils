// Package variable 提供动态值封装 Var，把任意值包装为支持链式类型转换的对象。
//
// 所有转换方法都复用 convert 与 empty 包的工具函数，对 nil 接收者、nil 值以及
// 接口中存放的类型化 nil 都做了安全处理，不会触发 panic。
//
// 示例：
//
//	v := variable.New("42")
//	fmt.Println(v.Int()) // 42
package variable

import (
	"github.com/black1552/go-utils/util/conv"
	"github.com/black1552/go-utils/util/empty"
)

// Var 是任意值的动态封装，零值 Var 可以安全使用，其封装值为 nil。
//
// 示例：
//
//	v := variable.New("hello")
//	fmt.Println(v.String()) // hello
type Var struct {
	// value 保存被封装的值，可能是任意类型，也可能是 nil。
	value any
}

// New 创建并返回一个 Var，value 可以是任意值，包括 nil。
//
// 示例：
//
//	v := variable.New("hello")
func New(value any) *Var {
	return &Var{value: value}
}

// Val 返回封装值本身，不做任何类型转换；接收者为 nil 时返回 nil。
//
// 示例：
//
//	raw := variable.New(42).Val() // 42
func (v *Var) Val() any {
	if v == nil {
		return nil
	}
	return v.value
}

// Interface 返回封装值本身，是 Val 的别名，保持与 GoFrame variable 一致的用法。
//
// 示例：
//
//	raw := variable.New([]int{1, 2}).Interface() // []int{1, 2}
func (v *Var) Interface() any {
	return v.Val()
}

// String 将封装值转换为字符串，nil 接收者或 nil 值返回空字符串。
//
// 示例：
//
//	s := variable.New(42).String() // "42"
func (v *Var) String() string {
	return conv.String(v.Val())
}

// Int 将封装值转换为 int，无法转换时返回 0。
//
// 示例：
//
//	n := variable.New("42").Int() // 42
func (v *Var) Int() int {
	return conv.Int(v.Val())
}

// Int64 将封装值转换为 int64，无法转换时返回 0。
//
// 示例：
//
//	n := variable.New("0x1F").Int64() // 31
func (v *Var) Int64() int64 {
	return conv.Int64(v.Val())
}

// Float64 将封装值转换为 float64，无法转换时返回 0。
//
// 示例：
//
//	f := variable.New("2.5").Float64() // 2.5
func (v *Var) Float64() float64 {
	return conv.Float64(v.Val())
}

// Bool 将封装值转换为 bool，nil 或无法转换时返回 false。
//
// 示例：
//
//	b := variable.New("off").Bool() // false
func (v *Var) Bool() bool {
	return conv.Bool(v.Val())
}

// Bytes 将封装值转换为 []byte，nil 接收者或 nil 值返回 nil。
//
// 示例：
//
//	b := variable.New("abc").Bytes() // []byte("abc")
func (v *Var) Bytes() []byte {
	return conv.Bytes(v.Val())
}

// Strings 将封装值转换为 []string，切片元素会被逐个转换。
//
// 示例：
//
//	ss := variable.New([]any{1, 2}).Strings() // []string{"1", "2"}
func (v *Var) Strings() []string {
	return conv.Strings(v.Val())
}

// InterfaceSlice 将封装值转换为 []any，支持切片、数组与 JSON 数组字符串。
//
// 示例：
//
//	items := variable.New([]int{1, 2}).InterfaceSlice() // []any{1, 2}
func (v *Var) InterfaceSlice() []any {
	return conv.SliceAny(v.Val())
}

// Map 将封装值转换为 map[string]any。
// 支持 map、结构体以及 JSON 对象格式的字符串或 []byte，无法转换时返回 nil。
//
// 示例：
//
//	m := variable.New(map[string]any{"name": "张三"}).Map() // map[string]any{"name": "张三"}
func (v *Var) Map() map[string]any {
	return conv.Map(v.Val())
}

// IsNil 判断封装值是否为 nil，包括接口中存放的类型化 nil；nil 接收者返回 true。
//
// 示例：
//
//	ok := variable.New(nil).IsNil() // true
func (v *Var) IsNil() bool {
	if v == nil {
		return true
	}
	return empty.IsNil(v.value)
}

// IsEmpty 判断封装值是否为空，nil 接收者返回 true。
// 判空规则与 empty.IsEmpty 一致：nil、零值、空字符串、空容器与零值结构体都视为空。
//
// 示例：
//
//	ok := variable.New("").IsEmpty() // true
func (v *Var) IsEmpty() bool {
	if v == nil {
		return true
	}
	return empty.IsEmpty(v.value)
}
