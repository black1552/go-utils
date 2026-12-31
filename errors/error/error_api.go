package error

import (
	"github.com/black1552/go-utils/errors/code"
)

// New 创建并返回一个带调用栈的错误。
//
// 示例：
//
//	err := error.New("用户不存在")
func New(text string) error {
	return &Error{
		stack: callers(),
		text:  text,
		code:  code.CodeNil,
	}
}

// Newf 创建并返回一个按 format 与 args 格式化的错误。
//
// 示例：
//
//	err := error.Newf("用户 %d 不存在", 1001)
func Newf(format string, args ...any) error {
	return &Error{
		stack: callers(),
		text:  format,
		args:  args,
		code:  code.CodeNil,
	}
}

// NewSkip 创建并返回一个错误，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.NewSkip(1, "用户不存在")
func NewSkip(skip int, text string) error {
	return &Error{
		stack: callers(skip),
		text:  text,
		code:  code.CodeNil,
	}
}

// NewSkipf 创建并返回一个格式化错误，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.NewSkipf(1, "用户 %d 不存在", 1001)
func NewSkipf(skip int, format string, args ...any) error {
	return &Error{
		stack: callers(skip),
		text:  format,
		args:  args,
		code:  code.CodeNil,
	}
}

// Wrap 使用 text 包装 err，err 为 nil 时返回 nil。
//
// 包装后的错误继承被包装错误的错误码。
//
// 示例：
//
//	err := error.Wrap(io.ErrClosedPipe, "写入失败")
func Wrap(err error, text string) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(),
		text:  text,
		code:  Code(err),
	}
}

// Wrapf 使用格式化文本包装 err，err 为 nil 时返回 nil，并继承错误码。
//
// 示例：
//
//	err := error.Wrapf(io.ErrClosedPipe, "写入 %s 失败", "数据")
func Wrapf(err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(),
		text:  format,
		args:  args,
		code:  Code(err),
	}
}

// WrapSkip 使用 text 包装 err，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.WrapSkip(1, err, "写入失败")
func WrapSkip(skip int, err error, text string) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(skip),
		text:  text,
		code:  Code(err),
	}
}

// WrapSkipf 使用格式化文本包装 err，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.WrapSkipf(1, err, "写入 %s 失败", "数据")
func WrapSkipf(skip int, err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(skip),
		text:  format,
		args:  args,
		code:  Code(err),
	}
}
