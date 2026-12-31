package error

import (
	"github.com/black1552/go-utils/errors/code"
)

// Code 返回错误的错误码，没有错误码时返回 code.CodeNil。
//
// 示例：
//
//	c := gerr.Code()
func (err *Error) Code() code.Code {
	if err == nil {
		return code.CodeNil
	}
	if err.code == code.CodeNil {
		return Code(err.Unwrap())
	}
	return err.code
}

// SetCode 设置错误的错误码。
//
// 示例：
//
//	gerr.SetCode(code.CodeInvalidParameter)
func (err *Error) SetCode(target code.Code) {
	if err == nil {
		return
	}
	err.code = target
}
