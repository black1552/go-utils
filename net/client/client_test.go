package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// restoreTimeout 在测试结束后恢复默认超时。
func restoreTimeout(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { SetTimeout(DefaultTimeout) })
}

// TestGetAndGetString 验证 GET 请求同时覆盖 Do 与字符串返回。
func TestGetAndGetString(t *testing.T) {
	restoreTimeout(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("期望 GET 方法，实际为 %s", r.Method)
		}
		_, _ = w.Write([]byte("hello"))
	}))
	defer server.Close()

	data, err := Get(server.URL)
	if err != nil {
		t.Fatalf("Get 请求失败：%v", err)
	}
	if string(data) != "hello" {
		t.Fatalf("Get 响应不符合预期：%q", string(data))
	}

	text, err := GetString(server.URL)
	if err != nil {
		t.Fatalf("GetString 请求失败：%v", err)
	}
	if text != "hello" {
		t.Fatalf("GetString 响应不符合预期：%q", text)
	}
}

// TestPostJSON 验证 JSON 提交与响应解析。
func TestPostJSON(t *testing.T) {
	restoreTimeout(t)

	type payload struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("期望 POST 方法，实际为 %s", r.Method)
		}
		if contentType := r.Header.Get("Content-Type"); contentType != "application/json" {
			t.Errorf("Content-Type 不符合预期：%s", contentType)
		}
		var received payload
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("解析 JSON 失败：%v", err)
		}
		if received.Name != "张三" || received.Age != 18 {
			t.Errorf("请求体不符合预期：%+v", received)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	data, err := PostJSON(server.URL, payload{Name: "张三", Age: 18})
	if err != nil {
		t.Fatalf("PostJSON 请求失败：%v", err)
	}
	var result map[string]bool
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("解析响应失败：%v", err)
	}
	if !result["ok"] {
		t.Fatalf("响应不符合预期：%s", string(data))
	}
}

// TestPostForm 验证表单提交。
func TestPostForm(t *testing.T) {
	restoreTimeout(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if contentType := r.Header.Get("Content-Type"); contentType != "application/x-www-form-urlencoded" {
			t.Errorf("Content-Type 不符合预期：%s", contentType)
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("解析表单失败：%v", err)
		}
		if r.PostForm.Get("name") != "张三" {
			t.Errorf("表单字段 name 不符合预期：%s", r.PostForm.Get("name"))
		}
		if r.PostForm.Get("age") != "18" {
			t.Errorf("表单字段 age 不符合预期：%s", r.PostForm.Get("age"))
		}
		_, _ = w.Write([]byte("form-ok"))
	}))
	defer server.Close()

	data, err := PostForm(server.URL, url.Values{"name": {"张三"}, "age": {"18"}})
	if err != nil {
		t.Fatalf("PostForm 请求失败：%v", err)
	}
	if string(data) != "form-ok" {
		t.Fatalf("PostForm 响应不符合预期：%q", string(data))
	}
}

// TestDo 验证自定义请求的发送。
func TestDo(t *testing.T) {
	restoreTimeout(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("期望 PUT 方法，实际为 %s", r.Method)
		}
		if r.Header.Get("X-Token") != "secret" {
			t.Errorf("请求头 X-Token 不符合预期：%s", r.Header.Get("X-Token"))
		}
		_, _ = w.Write([]byte("do-ok"))
	}))
	defer server.Close()

	request, err := http.NewRequest(http.MethodPut, server.URL, strings.NewReader("body"))
	if err != nil {
		t.Fatalf("创建请求失败：%v", err)
	}
	request.Header.Set("X-Token", "secret")

	data, err := Do(request)
	if err != nil {
		t.Fatalf("Do 请求失败：%v", err)
	}
	if string(data) != "do-ok" {
		t.Fatalf("Do 响应不符合预期：%q", string(data))
	}
}

// TestDoNilRequest 验证空请求返回中文错误。
func TestDoNilRequest(t *testing.T) {
	restoreTimeout(t)

	if _, err := Do(nil); err == nil {
		t.Fatal("期望空请求错误，实际返回 nil")
	} else if !strings.Contains(err.Error(), "请求不能为空") {
		t.Fatalf("错误信息不符合预期：%v", err)
	}
}

// TestGetInvalidURL 验证非法地址返回中文错误。
func TestGetInvalidURL(t *testing.T) {
	restoreTimeout(t)

	if _, err := Get("://bad-url"); err == nil {
		t.Fatal("期望创建请求错误，实际返回 nil")
	} else if !strings.Contains(err.Error(), "创建 GET 请求失败") {
		t.Fatalf("错误信息不符合预期：%v", err)
	}
}

// TestNon2xxError 验证非 2xx 响应返回包含状态码与响应体前 200 字节的错误。
func TestNon2xxError(t *testing.T) {
	restoreTimeout(t)

	tail := "TAIL-SHOULD-NOT-APPEAR"
	body := strings.Repeat("a", maxErrorBody) + tail
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	data, err := Get(server.URL)
	if err == nil {
		t.Fatal("期望非 2xx 错误，实际返回 nil")
	}
	if data != nil {
		t.Fatalf("非 2xx 时不应返回数据：%q", string(data))
	}
	message := err.Error()
	if !strings.Contains(message, "500") {
		t.Fatalf("错误信息缺少状态码：%s", message)
	}
	if !strings.Contains(message, strings.Repeat("a", maxErrorBody)) {
		t.Fatalf("错误信息缺少响应体前 200 字节：%s", message)
	}
	if strings.Contains(message, tail) {
		t.Fatalf("错误信息不应包含响应体 200 字节之后的内容：%s", message)
	}
}

// TestTimeout 验证超时设置生效。
func TestTimeout(t *testing.T) {
	restoreTimeout(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	defer server.Close()

	SetTimeout(50 * time.Millisecond)

	start := time.Now()
	_, err := Get(server.URL)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("期望超时错误，实际返回 nil")
	}
	if !strings.Contains(err.Error(), "发送 HTTP 请求失败") {
		t.Fatalf("错误信息不符合预期：%v", err)
	}
	if elapsed > 250*time.Millisecond {
		t.Fatalf("超时设置未生效，耗时：%v", elapsed)
	}
}

// TestSetTimeout 验证全局默认超时的设置与恢复。
func TestSetTimeout(t *testing.T) {
	restoreTimeout(t)

	SetTimeout(2 * time.Second)
	if currentTimeout() != 2*time.Second {
		t.Fatalf("超时设置未生效：%v", currentTimeout())
	}

	SetTimeout(0)
	if currentTimeout() != DefaultTimeout {
		t.Fatalf("非正数应恢复默认超时，实际：%v", currentTimeout())
	}

	SetTimeout(-time.Second)
	if currentTimeout() != DefaultTimeout {
		t.Fatalf("负数应恢复默认超时，实际：%v", currentTimeout())
	}
}
