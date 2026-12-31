// Package error 提供增强的错误处理能力，对应 GoFrame 的 gerror 包。
//
// 支持错误码、调用栈、包装与解包、Cause/Current/Equal/Is/As 以及
// 格式化输出等能力，仅依赖 Go 标准库与本项目的 errors/code 包。
//
// 示例：
//
//	err := error.NewCode(code.CodeNotFound, "用户不存在")
//	fmt.Println(err.Error()) // 用户不存在
//	fmt.Println(error.Code(err).Code()) // 65
package error

import (
	"github.com/black1552/go-utils/errors/code"
)

// IEqual 是 Equal 能力的接口。
type IEqual interface {
	error
	Equal(target error) bool
}

// ICode 是 Code 能力的接口。
type ICode interface {
	error
	Code() code.Code
}

// IStack 是 Stack 能力的接口。
type IStack interface {
	error
	Stack() string
}

// ICause 是 Cause 能力的接口。
type ICause interface {
	error
	Cause() error
}

// ICurrent 是 Current 能力的接口。
type ICurrent interface {
	error
	Current() error
}

// IUnwrap 是 Unwrap 能力的接口。
type IUnwrap interface {
	error
	Unwrap() error
}

// ITextArgs 是 Text 与 Args 能力的接口，主要用于 i18n 场景。
type ITextArgs interface {
	error
	Text() string
	Args() []any
}

// commaSeparatorSpace 是多个文本片段的分隔符。
const commaSeparatorSpace = ", "
