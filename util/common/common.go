// Package common 提供通用辅助函数，包括判空、panic 捕获与默认值处理。
package common

import (
	"fmt"
	"reflect"

	"github.com/black1552/go-utils/utils"
)

// IsEmpty 判断 value 是否为空，直接委托 utils.IsEmptyValue。
//
// 以下情况视为空：nil 或类型化 nil、false、数值 0、空字符串、空容器、
// 全零数组与全零结构体，以及实现了 IsEmpty() bool 接口且返回 true 的值。
// 非 nil 指针只判断指针本身，不会深入判断它指向的值。
//
// 示例：
//
//	common.IsEmpty("")      // true
//	common.IsEmpty(0)       // true
//	common.IsEmpty([]int{}) // true
//	common.IsEmpty("张三")   // false
func IsEmpty(value any) bool {
	return utils.IsEmptyValue(value)
}

// IsNil 判断 value 是否为 nil，直接委托 utils.IsNilValue。
//
// 除 nil 字面量外，它还能识别接口中存放的类型化 nil，
// 例如 nil 指针、nil 切片、nil map、nil 通道与 nil 函数。
// 非 nil 的空切片、空 map 不算 nil。
//
// 示例：
//
//	common.IsNil(nil)         // true
//	common.IsNil([]int(nil))  // true
//	common.IsNil([]int{})     // false
//	common.IsNil(0)           // false
func IsNil(value any) bool {
	return utils.IsNilValue(value)
}

// Try 执行 f，并把 f 中发生的 panic 转换为 error 返回。
//
// f 正常结束时返回 nil。panic 值会被包装为 error：
// panic 值本身是 error 时使用 %w 包装，可用 errors.Is/errors.As 追溯；
// 其他值使用 %v 格式化。f 为 nil 时调用它产生的 panic 同样会被捕获。
//
// 示例：
//
//	common.Try(func() {})                    // nil
//	err := common.Try(func() { panic("出错了") })
//	common.IsNil(err)                        // false
func Try(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = panicError(r)
		}
	}()
	f()
	return nil
}

// TryCatch 执行 f，并在 f 发生 panic 时调用 catch 处理转换后的 error。
//
// f 正常结束时不会调用 catch。catch 收到的 error 与 Try 返回的 error 一致。
// catch 为 nil 时 panic 会被忽略，不会继续向外传播；
// catch 自身发生的 panic 不在本函数的捕获范围内。
//
// 示例：
//
//	common.TryCatch(
//		func() { panic("出错了") },
//		func(err error) { fmt.Println(err) }, // 输出：panic: 出错了
//	)
func TryCatch(f func(), catch func(err error)) {
	if err := Try(f); err != nil && catch != nil {
		catch(err)
	}
}

// Default 返回 value；当 value 是类型 T 的零值时返回 def。
//
// 本函数只使用 reflect.Value.IsZero 比较 T 的零值，不使用 IsEmpty 语义。
// 因此空字符串、false、数值 0、nil 指针/切片/map、零值结构体属于零值；
// 而长度为 0 但非 nil 的切片/map、指向零值的非 nil 指针都不属于零值，会被原样返回。
// T 为接口类型时，只有接口本身为 nil 才算零值，接口中存放的 0 不算零值。
//
// 示例：
//
//	common.Default(0, 5)              // 5
//	common.Default(3, 5)              // 3
//	common.Default("", "默认值")       // "默认值"
//	common.Default([]int{}, []int{1}) // []int{}，非 nil 空切片不是零值
func Default[T any](value T, def T) T {
	if reflect.ValueOf(&value).Elem().IsZero() {
		return def
	}
	return value
}

// panicError 把 recover 到的值转换为 error。
func panicError(r any) error {
	if err, ok := r.(error); ok {
		return fmt.Errorf("panic: %w", err)
	}
	return fmt.Errorf("panic: %v", r)
}
