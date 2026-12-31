package error

import (
	"strings"

	"github.com/black1552/go-utils/errors/code"
)

// NewCode 创建带错误码与文本的错误，多个文本以逗号加空格连接。
//
// 示例：
//
//	err := error.NewCode(code.CodeNotFound, "用户不存在")
func NewCode(errorCode code.Code, text ...string) error {
	return &Error{
		stack: callers(),
		text:  strings.Join(text, commaSeparatorSpace),
		code:  errorCode,
	}
}

// NewCodef 创建带错误码与格式化文本的错误。
//
// 示例：
//
//	err := error.NewCodef(code.CodeNotFound, "用户 %d 不存在", 1001)
func NewCodef(errorCode code.Code, format string, args ...any) error {
	return &Error{
		stack: callers(),
		text:  format,
		args:  args,
		code:  errorCode,
	}
}

// NewCodeSkip 创建带错误码的错误，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.NewCodeSkip(code.CodeNotFound, 1, "用户不存在")
func NewCodeSkip(errorCode code.Code, skip int, text ...string) error {
	return &Error{
		stack: callers(skip),
		text:  strings.Join(text, commaSeparatorSpace),
		code:  errorCode,
	}
}

// NewCodeSkipf 创建带错误码的格式化错误，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.NewCodeSkipf(code.CodeNotFound, 1, "用户 %d 不存在", 1001)
func NewCodeSkipf(errorCode code.Code, skip int, format string, args ...any) error {
	return &Error{
		stack: callers(skip),
		text:  format,
		args:  args,
		code:  errorCode,
	}
}

// WrapCode 使用错误码与文本包装 err，err 为 nil 时返回 nil。
//
// 示例：
//
//	err := error.WrapCode(code.CodeOperationFailed, err, "操作失败")
func WrapCode(errorCode code.Code, err error, text ...string) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(),
		text:  strings.Join(text, commaSeparatorSpace),
		code:  errorCode,
	}
}

// WrapCodef 使用错误码与格式化文本包装 err，err 为 nil 时返回 nil。
//
// 示例：
//
//	err := error.WrapCodef(code.CodeOperationFailed, err, "操作 %s 失败", "写入")
func WrapCodef(errorCode code.Code, err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(),
		text:  format,
		args:  args,
		code:  errorCode,
	}
}

// WrapCodeSkip 使用错误码与文本包装 err，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.WrapCodeSkip(code.CodeOperationFailed, 1, err, "操作失败")
func WrapCodeSkip(errorCode code.Code, skip int, err error, text ...string) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(skip),
		text:  strings.Join(text, commaSeparatorSpace),
		code:  errorCode,
	}
}

// WrapCodeSkipf 使用错误码与格式化文本包装 err，skip 指定跳过的调用栈层数。
//
// 示例：
//
//	err := error.WrapCodeSkipf(code.CodeOperationFailed, 1, err, "操作 %s 失败", "写入")
func WrapCodeSkipf(errorCode code.Code, skip int, err error, format string, args ...any) error {
	if err == nil {
		return nil
	}
	return &Error{
		error: err,
		stack: callers(skip),
		text:  format,
		args:  args,
		code:  errorCode,
	}
}

// Code 返回错误链中的错误码。
//
// 若错误未实现 ICode 或 IUnwrap，则返回 code.CodeNil。
//
// 示例：
//
//	c := error.Code(err)
func Code(err error) code.Code {
	if err == nil {
		return code.CodeNil
	}
	if e, ok := err.(ICode); ok {
		return e.Code()
	}
	if e, ok := err.(IUnwrap); ok {
		return Code(e.Unwrap())
	}
	return code.CodeNil
}

// HasCode 判断错误链中是否包含指定错误码。
//
// 示例：
//
//	if error.HasCode(err, code.CodeNotFound) {
//		fmt.Println("资源不存在")
//	}
func HasCode(err error, target code.Code) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(ICode); ok && target == e.Code() {
		return true
	}
	if e, ok := err.(IUnwrap); ok {
		return HasCode(e.Unwrap(), target)
	}
	return false
}
