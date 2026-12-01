package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type echoResponse struct {
	Method string         `json:"method"`
	Body   map[string]any `json:"body"`
	Token  string         `json:"token"`
}

func TestSClientMethods(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var payload map[string]any
		_ = json.Unmarshal(body, &payload)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(echoResponse{
			Method: r.Method,
			Body:   payload,
			Token:  r.Header.Get("X-Token"),
		})
	}))
	defer server.Close()

	calls := map[string]func(*SClient[echoResponse]) (*echoResponse, error){
		http.MethodGet:    func(c *SClient[echoResponse]) (*echoResponse, error) { return c.Get(context.Background()) },
		http.MethodPost:   func(c *SClient[echoResponse]) (*echoResponse, error) { return c.Post(context.Background()) },
		http.MethodPut:    func(c *SClient[echoResponse]) (*echoResponse, error) { return c.Put(context.Background()) },
		http.MethodDelete: func(c *SClient[echoResponse]) (*echoResponse, error) { return c.Delete(context.Background()) },
		http.MethodPatch:  func(c *SClient[echoResponse]) (*echoResponse, error) { return c.Patch(context.Background()) },
	}

	for method, call := range calls {
		api := NewClient[echoResponse](
			map[string]any{"name": "张三"},
			server.URL,
			map[string]string{"X-Token": "abc"},
		)
		got, err := call(api)
		if err != nil {
			t.Fatalf("%s 请求失败：%v", method, err)
		}
		if got.Method != method {
			t.Errorf("%s 请求方法 = %q, want %q", method, got.Method, method)
		}
		if got.Body["name"] != "张三" {
			t.Errorf("%s 请求体 name = %v, want 张三", method, got.Body["name"])
		}
		if got.Token != "abc" {
			t.Errorf("%s 请求头 X-Token = %q, want abc", method, got.Token)
		}
	}
}

func TestSClientNestedStruct(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"data":{"name":"张三","age":18}}`))
	}))
	defer server.Close()

	type user struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	type response struct {
		Code int  `json:"code"`
		Data user `json:"data"`
	}

	api := NewClient[response](nil, server.URL, nil)
	got, err := api.Get(context.Background())
	if err != nil {
		t.Fatalf("Get() 返回错误：%v", err)
	}
	if got.Code != 0 || got.Data.Name != "张三" || got.Data.Age != 18 {
		t.Fatalf("响应解析结果 = %+v, want code=0 name=张三 age=18", got)
	}
}

func TestSClientRawStringBody(t *testing.T) {
	var received string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	api := NewClient[map[string]any](`{"name":"raw"}`, server.URL, nil)
	got, err := api.Post(context.Background())
	if err != nil {
		t.Fatalf("Post() 返回错误：%v", err)
	}
	if received != `{"name":"raw"}` {
		t.Fatalf("服务端收到请求体 %q, want 原样字符串", received)
	}
	if (*got)["ok"] != true {
		t.Fatalf("响应 = %v, want ok=true", got)
	}
}

func TestSClientErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer server.Close()

	api := NewClient[any](nil, server.URL, nil)
	if _, err := api.Get(context.Background()); err == nil {
		t.Fatal("服务端返回 500 时应返回错误")
	}
}

func TestSClientInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("not json"))
	}))
	defer server.Close()

	api := NewClient[any](nil, server.URL, nil)
	if _, err := api.Get(context.Background()); err == nil {
		t.Fatal("响应不是合法 JSON 时应返回错误")
	}
}

func TestSClientEmptyBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	api := NewClient[map[string]any](nil, server.URL, nil)
	got, err := api.Delete(context.Background())
	if err != nil {
		t.Fatalf("Delete() 返回错误：%v", err)
	}
	if got == nil || len(*got) != 0 {
		t.Fatalf("空响应 = %v, want 空 map", got)
	}
}

func TestSClientNilReceiver(t *testing.T) {
	var api *SClient[any]
	if _, err := api.Get(context.Background()); err == nil {
		t.Fatal("nil 客户端应返回错误")
	}
}

func TestSClientAnyAndSlice(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/object":
			_, _ = w.Write([]byte(`{"name":"张三","age":18}`))
		case "/list":
			_, _ = w.Write([]byte(`[{"name":"a"},{"name":"b"}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	anyClient := NewClient[any](nil, server.URL+"/object", nil)
	got, err := anyClient.Get(context.Background())
	if err != nil {
		t.Fatalf("任意类型响应返回错误：%v", err)
	}
	object, ok := (*got).(map[string]any)
	if !ok || object["name"] != "张三" {
		t.Fatalf("任意类型响应 = %#v, want map 且 name=张三", *got)
	}

	type item struct {
		Name string `json:"name"`
	}
	listClient := NewClient[[]item](nil, server.URL+"/list", nil)
	list, err := listClient.Get(context.Background())
	if err != nil {
		t.Fatalf("切片响应返回错误：%v", err)
	}
	if len(*list) != 2 || (*list)[0].Name != "a" || (*list)[1].Name != "b" {
		t.Fatalf("切片响应 = %+v, want [a b]", *list)
	}
}
