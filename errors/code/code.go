// Package code 提供通用错误码接口、常用错误码定义以及自定义错误码构造，
// 对应 GoFrame 的 gcode 包。
//
// 示例：
//
//	code := code.New(1001, "库存不足", nil)
//	err := error.NewCode(code, "商品库存不足")
package code

// Code 是通用错误码接口。
type Code interface {
	// Code 返回当前错误码的整数编号。
	Code() int

	// Message 返回当前错误码的简要描述。
	Message() string

	// Detail 返回错误码的扩展信息。
	Detail() any
}

// 常用错误码定义。
//
// 框架保留 code < 1000 的错误码。
var (
	CodeNil                       = localCode{-1, "", nil}        // 未指定错误码
	CodeOK                        = localCode{0, "OK", nil}       // 成功
	CodeInternalError             = localCode{50, "内部错误", nil}    // 内部发生错误
	CodeValidationFailed          = localCode{51, "验证失败", nil}    // 数据验证失败
	CodeDbOperationError          = localCode{52, "数据库操作错误", nil} // 数据库操作错误
	CodeInvalidParameter          = localCode{53, "参数无效", nil}    // 参数无效
	CodeMissingParameter          = localCode{54, "缺少参数", nil}    // 缺少参数
	CodeInvalidOperation          = localCode{55, "操作无效", nil}    // 操作无效
	CodeInvalidConfiguration      = localCode{56, "配置无效", nil}    // 配置无效
	CodeMissingConfiguration      = localCode{57, "配置缺失", nil}    // 缺少配置
	CodeNotImplemented            = localCode{58, "未实现", nil}     // 尚未实现
	CodeNotSupported              = localCode{59, "不支持", nil}     // 尚不支持
	CodeOperationFailed           = localCode{60, "操作失败", nil}    // 操作失败
	CodeNotAuthorized             = localCode{61, "未授权", nil}     // 未授权
	CodeSecurityReason            = localCode{62, "安全原因", nil}    // 安全原因
	CodeServerBusy                = localCode{63, "服务器繁忙", nil}   // 服务器繁忙
	CodeUnknown                   = localCode{64, "未知错误", nil}    // 未知错误
	CodeNotFound                  = localCode{65, "未找到", nil}     // 资源不存在
	CodeInvalidRequest            = localCode{66, "请求无效", nil}    // 请求无效
	CodeNecessaryPackageNotImport = localCode{67, "未导入必要的包", nil} // 缺少必要的包导入
	CodeInternalPanic             = localCode{68, "内部异常", nil}    // 内部发生 panic
	CodeBusinessValidationFailed  = localCode{300, "业务验证失败", nil} // 业务验证失败
)

// New 创建并返回一个错误码。
//
// 示例：
//
//	c := code.New(1001, "库存不足", nil)
func New(code int, message string, detail any) Code {
	return localCode{
		code:    code,
		message: message,
		detail:  detail,
	}
}

// WithCode 基于已有错误码创建新错误码，编号与消息沿用原错误码，扩展信息使用 detail。
//
// 示例：
//
//	c := code.WithCode(code.CodeInvalidParameter, map[string]any{"field": "name"})
func WithCode(code Code, detail any) Code {
	return localCode{
		code:    code.Code(),
		message: code.Message(),
		detail:  detail,
	}
}
