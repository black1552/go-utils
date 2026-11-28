// Package http 提供基于标准库 net/http 的轻量 HTTP 服务端与响应工具。
package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Response 是统一的 JSON 响应结构。
type Response struct {
	Code    int    `json:"code"`           // 业务状态码，0 表示成功
	Message string `json:"message"`        // 提示信息
	Data    any    `json:"data,omitempty"` // 业务数据
}

// JSON 以指定 HTTP 状态码输出 JSON 响应。
//
// 示例：
//
//	http.JSON(w, http.StatusOK, map[string]string{"name": "张三"})
func JSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// OK 输出成功响应（HTTP 200）。
//
// 示例：
//
//	http.OK(w, map[string]int{"count": 3})
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

// Fail 输出失败响应。
//
// 当 code 位于 400~599 时使用该值作为 HTTP 状态码，否则统一使用 200，
// 便于前端按业务码处理。
//
// 示例：
//
//	http.Fail(w, 400, "参数错误")
func Fail(w http.ResponseWriter, code int, message string) {
	status := http.StatusOK
	if code >= 400 && code <= 599 {
		status = code
	}
	JSON(w, status, Response{Code: code, Message: message})
}

// BindJSON 将请求体解析到 v，请求体大小限制为 1MB。
//
// 示例：
//
//	var req struct{ Name string }
//	err := http.BindJSON(r, &req)
func BindJSON(r *http.Request, v any) error {
	if r == nil || r.Body == nil {
		return errors.New("http: 请求体为空")
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(v); err != nil {
		return fmt.Errorf("解析 JSON 请求体失败：%w", err)
	}
	return nil
}

// Param 返回查询参数 name 的值，不存在时返回 def 的第一个值或空字符串。
//
// 示例：
//
//	name := http.Param(r, "name", "匿名")
func Param(r *http.Request, name string, def ...string) string {
	if r == nil {
		return ""
	}
	if value := r.URL.Query().Get(name); value != "" {
		return value
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// QueryInt 返回查询参数的整数值，不存在或解析失败时返回 def 的第一个值。
//
// 示例：
//
//	page := http.QueryInt(r, "page", 1)
func QueryInt(r *http.Request, name string, def ...int) int {
	defaultValue := 0
	if len(def) > 0 {
		defaultValue = def[0]
	}
	if r == nil {
		return defaultValue
	}
	value, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return defaultValue
	}
	return value
}

// Server 是对 http.Server 的轻量封装。
type Server struct {
	server *http.Server
}

// NewServer 创建 HTTP 服务端实例。
//
// 示例：
//
//	srv := http.NewServer(":8080", mux)
func NewServer(addr string, handler http.Handler) *Server {
	return &Server{
		server: &http.Server{
			Addr:              addr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		},
	}
}

// Start 启动 HTTP 服务并阻塞，直到服务关闭或发生错误。
//
// 示例：
//
//	err := http.NewServer(":8080", mux).Start()
func (s *Server) Start() error {
	if s == nil || s.server == nil {
		return errors.New("http: Server 未初始化")
	}
	if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("启动 HTTP 服务失败：%w", err)
	}
	return nil
}

// Stop 优雅关闭 HTTP 服务。
//
// 未传 ctx 时使用 5 秒超时；传入的 ctx 为 nil 时按 context.Background 处理。
//
// 示例：
//
//	_ = srv.Stop(context.Background())
func (s *Server) Stop(ctx ...context.Context) error {
	if s == nil || s.server == nil {
		return nil
	}
	timeoutCtx := context.Background()
	var cancel context.CancelFunc
	if len(ctx) > 0 && ctx[0] != nil {
		timeoutCtx = ctx[0]
	} else {
		timeoutCtx, cancel = context.WithTimeout(timeoutCtx, 5*time.Second)
		defer cancel()
	}
	if err := s.server.Shutdown(timeoutCtx); err != nil {
		return fmt.Errorf("关闭 HTTP 服务失败：%w", err)
	}
	return nil
}

// Addr 返回服务端实际监听的地址；未启动时返回配置地址。
//
// 示例：
//
//	addr := srv.Addr()
func (s *Server) Addr() string {
	if s == nil || s.server == nil {
		return ""
	}
	return s.server.Addr
}
