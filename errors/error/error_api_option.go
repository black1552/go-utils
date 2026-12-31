package error

import (
	"github.com/black1552/go-utils/errors/code"
)

// Option 是创建错误的选项。
type Option struct {
	Error error     // 被包装的错误
	Stack bool      // 是否记录调用栈
	Text  string    // 错误文本，对应 New* 系列函数
	Args  []any     // 格式化参数
	Code  code.Code // 错误码
}

// NewWithOption 根据 Option 创建自定义错误。
//
// 示例：
//
//	err := error.NewWithOption(error.Option{
//		Text:  "用户不存在",
//		Stack: true,
//		Code:  code.CodeNotFound,
//	})
func NewWithOption(option Option) error {
	err := &Error{
		error: option.Error,
		text:  option.Text,
		args:  option.Args,
		code:  option.Code,
	}
	if option.Stack {
		err.stack = callers()
	}
	return err
}

// NewOption 根据 Option 创建自定义错误。
//
// Deprecated: 请使用 NewWithOption。
func NewOption(option Option) error {
	return NewWithOption(option)
}
