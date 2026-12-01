// Package client 基于标准库实现常用的 HTTP 客户端能力。
//
// 基础请求函数仅依赖标准库，提供 GET 请求、JSON 提交、表单提交、
// 自定义请求以及统一的超时与错误处理；SClient 泛型客户端复用项目的
// log 与 util/conv 包，用于发送 JSON 请求并把响应解析为指定类型。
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

	"github.com/black1552/go-utils/log"
	"github.com/black1552/go-utils/util/conv"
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

// SClient 是泛型 JSON HTTP 客户端，保存请求体、URL 与请求头，
// 调用 Get/Post/Put/Delete/Patch 时发起请求，并把响应 JSON 解析为类型 R。
//
// SClient 可以被多次调用；每次调用都会使用保存的请求内容重新发送。
//
// 示例：
//
//	type User struct {
//		Name string `json:"name"`
//	}
//
//	api := client.NewClient[User](
//		map[string]any{"name": "张三"},
//		"https://example.com/api/user",
//		map[string]string{"Authorization": "Bearer token"},
//	)
//	user, err := api.Post(context.Background())
//	fmt.Println(user.Name)
type SClient[R any] struct {
	request any
	header  map[string]string
	url     string
}

// NewClient 创建泛型 JSON HTTP 客户端。
//
// request 为请求体：string、[]byte 会原样发送，其它类型会序列化为 JSON；
// url 为请求地址；header 为附加请求头，传入 nil 表示不附加。
// Content-Type 默认为 application/json，header 中的同名项会覆盖默认值。
//
// 示例：
//
//	api := client.NewClient[map[string]any](
//		map[string]any{"page": 1},
//		"https://example.com/api/list",
//		nil,
//	)
//	result, err := api.Get(context.Background())
func NewClient[R any](request any, url string, header map[string]string) *SClient[R] {
	return &SClient[R]{
		request: request,
		header:  header,
		url:     url,
	}
}

// Get 发起 GET 请求并解析响应。
//
// 示例：
//
//	result, err := api.Get(context.Background())
func (c *SClient[R]) Get(ctx context.Context) (*R, error) {
	return c.do(ctx, http.MethodGet)
}

// Post 发起 POST 请求并解析响应。
//
// 示例：
//
//	result, err := api.Post(context.Background())
func (c *SClient[R]) Post(ctx context.Context) (*R, error) {
	return c.do(ctx, http.MethodPost)
}

// Put 发起 PUT 请求并解析响应。
//
// 示例：
//
//	result, err := api.Put(context.Background())
func (c *SClient[R]) Put(ctx context.Context) (*R, error) {
	return c.do(ctx, http.MethodPut)
}

// Delete 发起 DELETE 请求并解析响应。
//
// 示例：
//
//	result, err := api.Delete(context.Background())
func (c *SClient[R]) Delete(ctx context.Context) (*R, error) {
	return c.do(ctx, http.MethodDelete)
}

// Patch 发起 PATCH 请求并解析响应。
//
// 示例：
//
//	result, err := api.Patch(context.Background())
func (c *SClient[R]) Patch(ctx context.Context) (*R, error) {
	return c.do(ctx, http.MethodPatch)
}

// do 发送指定方法的请求，并把响应 JSON 转换为 R。
func (c *SClient[R]) do(ctx context.Context, method string) (*R, error) {
	if c == nil {
		return nil, fmt.Errorf("HTTP 客户端不能为空")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	payload, err := marshalRequestBody(c.request)
	if err != nil {
		return nil, err
	}
	log.Infof("请求 URL：%s，方法：%s，请求头：%v，请求内容：%s", c.url, method, c.header, payload)

	request, err := http.NewRequestWithContext(ctx, method, c.url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("创建 %s 请求失败：%w", method, err)
	}
	request.Header.Set("Content-Type", "application/json")
	for key, value := range c.header {
		request.Header.Set(key, value)
	}

	data, err := Do(request)
	if err != nil {
		log.Errorf("请求 %s 失败：%v", c.url, err)
		return nil, err
	}
	if len(bytes.TrimSpace(data)) == 0 {
		var zero R
		return &zero, nil
	}

	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		log.Errorf("解析响应体失败：%v", err)
		return nil, fmt.Errorf("解析响应 JSON 失败：%w", err)
	}
	var result R
	if err := conv.Scan(raw, &result); err != nil {
		log.Errorf("转换响应数据失败：%v", err)
		return nil, fmt.Errorf("转换响应数据失败：%w", err)
	}
	return &result, nil
}

// marshalRequestBody 把请求体转换为待发送的字节。
//
// string 与 []byte 视为已经序列化好的请求体，原样发送；nil 发送 null；
// 其它类型使用 encoding/json 序列化。
func marshalRequestBody(request any) ([]byte, error) {
	switch value := request.(type) {
	case nil:
		return []byte("null"), nil
	case string:
		return []byte(value), nil
	case []byte:
		return value, nil
	default:
		data, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("序列化请求体失败：%w", err)
		}
		return data, nil
	}
}
