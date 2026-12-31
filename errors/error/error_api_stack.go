package error

import (
	"errors"
	"runtime"
)

// stack 保存程序调用栈的程序计数器。
type stack []uintptr

const (
	// maxStackDepth 是错误回溯的最大栈深度。
	maxStackDepth = 64
)

// Cause 返回错误的根本原因。
//
// 示例：
//
//	root := error.Cause(err)
func Cause(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(ICause); ok {
		return e.Cause()
	}
	if e, ok := err.(IUnwrap); ok {
		return Cause(e.Unwrap())
	}
	return err
}

// Stack 返回错误的调用栈字符串；错误不支持调用栈时直接返回错误文本。
//
// 示例：
//
//	fmt.Println(error.Stack(err))
func Stack(err error) string {
	if err == nil {
		return ""
	}
	if e, ok := err.(IStack); ok {
		return e.Stack()
	}
	return err.Error()
}

// Current 返回当前层级的错误，当前错误为 nil 时返回 nil。
//
// 示例：
//
//	cur := error.Current(err)
func Current(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(ICurrent); ok {
		return e.Current()
	}
	return err
}

// Unwrap 返回下一层错误，当前错误或下一层错误不存在时返回 nil。
//
// 示例：
//
//	next := error.Unwrap(err)
func Unwrap(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(IUnwrap); ok {
		return e.Unwrap()
	}
	return nil
}

// HasStack 判断错误是否实现了 IStack 接口。
//
// 示例：
//
//	if error.HasStack(err) {
//		fmt.Println(error.Stack(err))
//	}
func HasStack(err error) bool {
	_, ok := err.(IStack)
	return ok
}

// Equal 判断两个错误是否相等。
//
// 默认比较逻辑下，Error 的错误码与文本都相同即视为相等。
//
// 示例：
//
//	if error.Equal(err1, err2) {
//		fmt.Println("错误相同")
//	}
func Equal(err, target error) bool {
	if err == target {
		return true
	}
	if e, ok := err.(IEqual); ok {
		return e.Equal(target)
	}
	if e, ok := target.(IEqual); ok {
		return e.Equal(err)
	}
	return false
}

// Is 判断错误链中是否包含目标错误。
//
// 与标准库 errors.Is 行为一致。
//
// 示例：
//
//	if error.Is(err, io.ErrClosedPipe) {
//		fmt.Println("管道已关闭")
//	}
func Is(err, target error) bool {
	return errors.Is(err, target)
}

// As 查找错误链中第一个匹配 target 的错误，并将其赋值给 target。
//
// 与标准库 errors.As 行为一致。
//
// 示例：
//
//	var gerr *error.Error
//	if error.As(err, &gerr) {
//		fmt.Println(gerr.Code())
//	}
func As(err error, target any) bool {
	return errors.As(err, target)
}

// HasError 判断错误链中是否包含目标错误。
//
// Deprecated: 请使用 Is。
func HasError(err, target error) bool {
	return errors.Is(err, target)
}

// callers 返回调用栈的程序计数器数组。
func callers(skip ...int) stack {
	var (
		pcs [maxStackDepth]uintptr
		n   = 3
	)
	if len(skip) > 0 {
		n += skip[0]
	}
	return pcs[:runtime.Callers(n, pcs[:])]
}
