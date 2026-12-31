package error

import (
	"encoding/json"
)

// MarshalJSON 实现 json.Marshaler 接口，使用错误字符串序列化。
//
// 示例：
//
//	data, _ := json.Marshal(gerr)
func (err *Error) MarshalJSON() ([]byte, error) {
	return json.Marshal(err.Error())
}
