package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONAndOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	OK(recorder, map[string]int{"count": 3})

	if recorder.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", recorder.Code)
	}
	if contentType := recorder.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") {
		t.Errorf("Content-Type = %q", contentType)
	}
	var response Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}
	if response.Code != 0 || response.Message != "ok" {
		t.Errorf("响应 = %+v", response)
	}
}

func TestFail(t *testing.T) {
	recorder := httptest.NewRecorder()
	Fail(recorder, http.StatusBadRequest, "参数错误")
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("业务码为 400 时 HTTP 状态 = %d，期望 400", recorder.Code)
	}

	recorder = httptest.NewRecorder()
	Fail(recorder, 1001, "自定义业务错误")
	if recorder.Code != http.StatusOK {
		t.Errorf("非 HTTP 业务码时状态 = %d，期望 200", recorder.Code)
	}
	var response Response
	_ = json.Unmarshal(recorder.Body.Bytes(), &response)
	if response.Code != 1001 || response.Message != "自定义业务错误" {
		t.Errorf("响应 = %+v", response)
	}
}

func TestBindJSON(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}
	httpRequest := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"张三"}`))
	var req request
	if err := BindJSON(httpRequest, &req); err != nil {
		t.Fatalf("BindJSON 失败: %v", err)
	}
	if req.Name != "张三" {
		t.Errorf("Name = %q", req.Name)
	}

	badRequest := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"unknown":1}`))
	if err := BindJSON(badRequest, &req); err == nil {
		t.Error("未知字段应返回错误")
	}
	invalidRequest := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{`))
	if err := BindJSON(invalidRequest, &req); err == nil {
		t.Error("非法 JSON 应返回错误")
	}
	if err := BindJSON(nil, &req); err == nil {
		t.Error("nil 请求应返回错误")
	}
}

func TestParamAndQueryInt(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/?name=张三&page=3", nil)
	if got := Param(request, "name"); got != "张三" {
		t.Errorf("Param = %q", got)
	}
	if got := Param(request, "missing", "默认值"); got != "默认值" {
		t.Errorf("Param 默认值 = %q", got)
	}
	if got := QueryInt(request, "page"); got != 3 {
		t.Errorf("QueryInt = %d", got)
	}
	if got := QueryInt(request, "missing", 1); got != 1 {
		t.Errorf("QueryInt 默认值 = %d", got)
	}
	if got := QueryInt(httptest.NewRequest(http.MethodGet, "/?page=abc", nil), "page", 2); got != 2 {
		t.Errorf("非法整数应返回默认值，实际 %d", got)
	}
}

func TestServer(t *testing.T) {
	srv := NewServer("127.0.0.1:0", http.NewServeMux())
	if srv.Addr() != "127.0.0.1:0" {
		t.Errorf("Addr = %q", srv.Addr())
	}

	// 未启动的服务直接 Stop 不应报错。
	if err := srv.Stop(context.Background()); err != nil {
		t.Errorf("Stop 失败: %v", err)
	}

	bad := NewServer("127.0.0.1:-1", http.NewServeMux())
	if err := bad.Start(); err == nil {
		t.Error("非法地址启动应返回错误")
	}

	var nilServer *Server
	if err := nilServer.Start(); err == nil {
		t.Error("nil Server 启动应返回错误")
	}
	if err := nilServer.Stop(); err != nil {
		t.Errorf("nil Server Stop 应返回 nil，实际 %v", err)
	}
}
