package error

import (
	"fmt"
	"io"
)

// Format 实现 fmt.Formatter 接口。
//
//	%v, %s   ：输出完整错误字符串
//	%-v, %-s ：输出当前层级错误字符串
//	%+s      ：输出完整调用栈
//	%+v      ：输出错误字符串与完整调用栈
//
// 示例：
//
//	fmt.Printf("%+v\n", gerr)
func (err *Error) Format(s fmt.State, verb rune) {
	switch verb {
	case 's', 'v':
		switch {
		case s.Flag('-'):
			if err.text != "" {
				_, _ = io.WriteString(s, err.TextWithArgs())
			} else {
				_, _ = io.WriteString(s, err.Error())
			}
		case s.Flag('+'):
			if verb == 's' {
				_, _ = io.WriteString(s, err.Stack())
			} else {
				_, _ = io.WriteString(s, err.Error()+"\n"+err.Stack())
			}
		default:
			_, _ = io.WriteString(s, err.Error())
		}
	}
}
