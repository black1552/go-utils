package error

import (
	"errors"
	"fmt"

	"github.com/black1552/go-utils/errors/code"
)

// Error 是支持错误码、调用栈与包装能力的自定义错误。
type Error struct {
	error error     // 被包装的错误
	stack stack     // 创建或包装错误时记录的调用栈
	text  string    // 创建错误时指定的文本，可能为空
	args  []any     // 格式化文本的参数
	code  code.Code // 错误码
}

// Error 实现 error 接口，返回完整的错误字符串。
//
// 示例：
//
//	fmt.Println(err.Error())
func (err *Error) Error() string {
	if err == nil {
		return ""
	}
	errStr := err.TextWithArgs()
	if errStr == "" && err.code != nil {
		errStr = err.code.Message()
	}
	if err.error != nil {
		if errStr != "" {
			errStr += ": "
		}
		errStr += err.error.Error()
	}
	return errStr
}

// Cause 返回根本原因错误。
//
// 示例：
//
//	root := gerr.Cause()
func (err *Error) Cause() error {
	if err == nil {
		return nil
	}
	loop := err
	for loop != nil {
		if loop.error != nil {
			if e, ok := loop.error.(*Error); ok {
				loop = e
			} else if e, ok := loop.error.(ICause); ok {
				return e.Cause()
			} else {
				return loop.error
			}
		} else {
			// 兼容 github.com/pkg/errors 的 Cause 行为。
			return errors.New(loop.TextWithArgs())
		}
	}
	return nil
}

// Current 返回当前层级的错误，接收者为 nil 时返回 nil。
//
// 示例：
//
//	cur := gerr.Current()
func (err *Error) Current() error {
	if err == nil {
		return nil
	}
	return &Error{
		error: nil,
		stack: err.stack,
		text:  err.text,
		args:  err.args,
		code:  err.code,
	}
}

// Unwrap 返回被包装的下一层错误。
//
// 示例：
//
//	next := gerr.Unwrap()
func (err *Error) Unwrap() error {
	if err == nil {
		return nil
	}
	return err.error
}

// Equal 判断当前错误与目标错误是否相等。
//
// 错误码与文本都相同时视为相等。
//
// 示例：
//
//	if gerr.Equal(target) {
//		fmt.Println("错误相同")
//	}
func (err *Error) Equal(target error) bool {
	if err == target {
		return true
	}
	if err.code != Code(target) {
		return false
	}
	if err.TextWithArgs() != fmt.Sprintf(`%-s`, target) {
		return false
	}
	return true
}

// TextWithArgs 返回使用参数格式化后的错误文本。
//
// 示例：
//
//	text := gerr.TextWithArgs()
func (err *Error) TextWithArgs() string {
	if len(err.args) > 0 {
		return fmt.Sprintf(err.text, err.args...)
	}
	return err.text
}

// Text 返回创建错误时指定的文本。
//
// 示例：
//
//	text := gerr.Text()
func (err *Error) Text() string {
	return err.text
}

// Args 返回创建错误时指定的格式化参数。
//
// 示例：
//
//	args := gerr.Args()
func (err *Error) Args() []any {
	return err.args
}
