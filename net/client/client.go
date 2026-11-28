// Package client 基于标准库实现常用的 HTTP 客户端能力。
//
// 该包仅依赖标准库，提供 GET 请求、JSON 提交、表单提交、自定义请求
// 以及统一的超时与错误处理。
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// DefaultTimeout 是 HTTP 客户端的默认请求超时时间。
const DefaultTimeout = 30 * time.Second

// maxErrorBody 是错误信息中携带的响应体最大字节数。
const maxErrorBody = 200

// sharedClient 是所有请求共享的 HTTP 客户端。
var sharedClient = &http.Client{}

// timeoutNanos 保存当前全局默认超时时间（纳秒）。
var timeoutNanos atomic.Int64

func init() {
	timeoutNanos.Store(int64(DefaultTimeout))
}

// SetTimeout 设置全局默认请求超时时间。
//
// 传入小于等于 0 的值时恢复默认的 30 秒。
//
// 示例：
//
//	client.SetTimeout(5 * time.Second)
func SetTimeout(d time.Duration) {
	if d <= 0 {
		d = DefaultTimeout
	}
	timeoutNanos.Store(int64(d))
}

// currentTimeout 返回当前全局默认超时时间。
func currentTimeout() time.Duration {
	return time.Duration(timeoutNanos.Load())
}

// Get 发起 GET 请求并返回响应体。
//
// 示例：
//
//	data, err := client.Get("https://example.com")
func Get(url string) ([]byte, error) {
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("创建 GET 请求失败：%w", err)
	}
	return Do(request)
}

// GetString 发起 GET 请求并以字符串形式返回响应体。
//
// 示例：
//
//	text, err := client.GetString("https://example.com")
func GetString(url string) (string, error) {
	data, err := Get(url)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// PostJSON 以 JSON 形式提交数据并返回响应体。
//
// 请求头 Content-Type 为 application/json。
//
// 示例：
//
//	data, err := client.PostJSON("https://example.com/api", map[string]any{"name": "张三"})
func PostJSON(url string, body any) ([]byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("序列化 JSON 请求体失败：%w", err)
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("创建 POST 请求失败：%w", err)
	}
	request.Header.Set("Content-Type", "application/json")
	return Do(request)
}

// PostForm 以表单形式提交数据并返回响应体。
//
// 请求头 Content-Type 为 application/x-www-form-urlencoded。
//
// 示例：
//
//	data, err := client.PostForm("https://example.com/api", url.Values{"name": {"张三"}})
func PostForm(url string, values url.Values) ([]byte, error) {
	request, err := http.NewRequest(http.MethodPost, url, strings.NewReader(values.Encode()))
	if err != nil {
		return nil, fmt.Errorf("创建表单请求失败：%w", err)
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return Do(request)
}

// Do 发送自定义请求并返回响应体。
//
// 请求会附带全局默认超时（默认 30 秒，可通过 SetTimeout 调整）；
// 当响应状态码不在 2xx 范围内时，返回包含状态码与响应体前 200 字节的错误。
//
// 示例：
//
//	request, _ := http.NewRequest(http.MethodGet, "https://example.com", nil)
//	data, err := client.Do(request)
func Do(request *http.Request) ([]byte, error) {
	if request == nil {
		return nil, fmt.Errorf("请求不能为空")
	}
	ctx, cancel := context.WithTimeout(request.Context(), currentTimeout())
	defer cancel()
	response, err := sharedClient.Do(request.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("发送 HTTP 请求失败：%w", err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("读取 HTTP 响应体失败：%w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("HTTP 请求失败：状态码 %d，响应体：%s", response.StatusCode, preview(data))
	}
	return data, nil
}

// preview 返回响应体前 200 字节，用于错误信息。
func preview(data []byte) string {
	if len(data) > maxErrorBody {
		data = data[:maxErrorBody]
	}
	return string(data)
}
