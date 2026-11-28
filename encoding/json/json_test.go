package json

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// testJSON 是测试使用的 JSON 文档，覆盖对象、数组、数字、布尔、字符串数组与 null。
const testJSON = `{
	"name": "gopher",
	"age": 12,
	"price": 12.5,
	"big": 9007199254740993,
	"count": "42",
	"badNum": "abc",
	"active": true,
	"disabled": false,
	"address": {"city": "北京", "zip": "100000"},
	"tags": ["go", "json", "json"],
	"scores": [88, 92.5, 100],
	"users": [
		{"id": 1, "name": "alice"},
		{"id": 2, "name": "bob"}
	],
	"empty": null
}`

// newTestJSON 解析测试文档，解析失败时终止当前测试。
func newTestJSON(t *testing.T) *Json {
	t.Helper()
	j, err := NewString(testJSON)
	if err != nil {
		t.Fatalf("NewString() 解析测试文档失败: %v", err)
	}
	return j
}

func TestNew(t *testing.T) {
	t.Run("合法字节切片", func(t *testing.T) {
		j, err := New([]byte(`{"a":1,"b":[1,2]}`))
		if err != nil {
			t.Fatalf("New() 返回错误: %v", err)
		}
		if got := j.GetInt("a"); got != 1 {
			t.Errorf("GetInt(a) = %d, 期望 1", got)
		}
		if got := j.GetInt("b.1"); got != 2 {
			t.Errorf("GetInt(b.1) = %d, 期望 2", got)
		}
	})

	t.Run("合法字符串", func(t *testing.T) {
		j, err := NewString(`{"a":"x"}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if got := j.GetString("a"); got != "x" {
			t.Errorf("GetString(a) = %q, 期望 x", got)
		}
	})

	t.Run("数字使用 json.Number 保留精度", func(t *testing.T) {
		j, err := NewString(`{"n":9007199254740993}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		value := j.Get("n")
		if _, ok := value.(json.Number); !ok {
			t.Fatalf("Get(n) 类型 = %T, 期望 json.Number", value)
		}
		if got := j.GetInt64("n"); got != 9007199254740993 {
			t.Errorf("GetInt64(n) = %d, 期望 9007199254740993", got)
		}
	})

	t.Run("非法 JSON 返回错误", func(t *testing.T) {
		inputs := []string{"", "{", `{"a":}`, "not json", "[1,]", `{"a":1,}`}
		for _, input := range inputs {
			if _, err := NewString(input); err == nil {
				t.Errorf("NewString(%q) 未返回错误", input)
			}
			if _, err := New([]byte(input)); err == nil {
				t.Errorf("New(%q) 未返回错误", input)
			}
		}
	})
}

func TestJsonGet(t *testing.T) {
	j := newTestJSON(t)

	tests := []struct {
		name string
		path string
		want any
	}{
		{name: "顶层字符串", path: "name", want: "gopher"},
		{name: "嵌套对象", path: "address.city", want: "北京"},
		{name: "数组对象字段", path: "users.0.name", want: "alice"},
		{name: "数组对象数字", path: "users.1.id", want: json.Number("2")},
		{name: "数组末尾元素", path: "tags.2", want: "json"},
		{name: "数组浮点数字", path: "scores.1", want: json.Number("92.5")},
		{name: "null 值", path: "empty", want: nil},
		{name: "不存在的键", path: "missing", want: nil},
		{name: "数组下标越界", path: "users.5", want: nil},
		{name: "数组下标非数字", path: "users.abc", want: nil},
		{name: "穿过标量", path: "name.x", want: nil},
		{name: "穿过字符串字段", path: "address.city.x", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := j.Get(tt.path); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Get(%q) = %#v, 期望 %#v", tt.path, got, tt.want)
			}
		})
	}

	t.Run("空路径返回根节点", func(t *testing.T) {
		root, ok := j.Get("").(map[string]any)
		if !ok {
			t.Fatalf("Get(\"\") 类型 = %T, 期望 map[string]any", j.Get(""))
		}
		if root["name"] != "gopher" {
			t.Errorf("根节点 name = %#v, 期望 gopher", root["name"])
		}
	})

	t.Run("nil 接收者返回 nil", func(t *testing.T) {
		var nilJSON *Json
		if got := nilJSON.Get("a"); got != nil {
			t.Errorf("nilJson.Get(a) = %#v, 期望 nil", got)
		}
	})
}

func TestGetString(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want string
	}{
		{path: "name", want: "gopher"},
		{path: "age", want: "12"},
		{path: "price", want: "12.5"},
		{path: "active", want: "true"},
		{path: "empty", want: ""},
		{path: "missing", want: ""},
		{path: "address.city.x", want: ""},
	}
	for _, tt := range tests {
		if got := j.GetString(tt.path); got != tt.want {
			t.Errorf("GetString(%q) = %q, 期望 %q", tt.path, got, tt.want)
		}
	}

	t.Run("nil 接收者", func(t *testing.T) {
		var nilJSON *Json
		if got := nilJSON.GetString("a"); got != "" {
			t.Errorf("nilJson.GetString(a) = %q, 期望空字符串", got)
		}
	})
}

func TestGetInt(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want int
	}{
		{path: "age", want: 12},
		{path: "price", want: 12},
		{path: "big", want: 9007199254740993},
		{path: "users.1.id", want: 2},
		{path: "count", want: 42},
		{path: "badNum", want: 0},
		{path: "empty", want: 0},
		{path: "missing", want: 0},
		{path: "name", want: 0},
	}
	for _, tt := range tests {
		if got := j.GetInt(tt.path); got != tt.want {
			t.Errorf("GetInt(%q) = %d, 期望 %d", tt.path, got, tt.want)
		}
	}
}

func TestGetInt64(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want int64
	}{
		{path: "big", want: 9007199254740993},
		{path: "age", want: 12},
		{path: "price", want: 12},
		{path: "count", want: 42},
		{path: "missing", want: 0},
	}
	for _, tt := range tests {
		if got := j.GetInt64(tt.path); got != tt.want {
			t.Errorf("GetInt64(%q) = %d, 期望 %d", tt.path, got, tt.want)
		}
	}
}

func TestGetFloat64(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want float64
	}{
		{path: "price", want: 12.5},
		{path: "age", want: 12},
		{path: "count", want: 42},
		{path: "scores.1", want: 92.5},
		{path: "badNum", want: 0},
		{path: "missing", want: 0},
	}
	for _, tt := range tests {
		if got := j.GetFloat64(tt.path); got != tt.want {
			t.Errorf("GetFloat64(%q) = %v, 期望 %v", tt.path, got, tt.want)
		}
	}
}

func TestGetBool(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want bool
	}{
		{path: "active", want: true},
		{path: "disabled", want: false},
		{path: "age", want: true},
		{path: "missing", want: false},
		{path: "badNum", want: false},
	}
	for _, tt := range tests {
		if got := j.GetBool(tt.path); got != tt.want {
			t.Errorf("GetBool(%q) = %v, 期望 %v", tt.path, got, tt.want)
		}
	}

	t.Run("字符串布尔值", func(t *testing.T) {
		boolJSON, err := NewString(`{"yes":"true","no":"false"}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if !boolJSON.GetBool("yes") {
			t.Error("GetBool(yes) = false, 期望 true")
		}
		if boolJSON.GetBool("no") {
			t.Error("GetBool(no) = true, 期望 false")
		}
	})
}

func TestGetStringSlice(t *testing.T) {
	j := newTestJSON(t)

	if got, want := j.GetStringSlice("tags"), []string{"go", "json", "json"}; !reflect.DeepEqual(got, want) {
		t.Errorf("GetStringSlice(tags) = %#v, 期望 %#v", got, want)
	}
	if got, want := j.GetStringSlice("scores"), []string{"88", "92.5", "100"}; !reflect.DeepEqual(got, want) {
		t.Errorf("GetStringSlice(scores) = %#v, 期望 %#v", got, want)
	}

	for _, path := range []string{"name", "address", "missing", "empty"} {
		if got := j.GetStringSlice(path); got != nil {
			t.Errorf("GetStringSlice(%q) = %#v, 期望 nil", path, got)
		}
	}

	t.Run("Set 写入的 []string", func(t *testing.T) {
		setJSON, err := NewString(`{}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := setJSON.Set("list", []string{"a", "b"}); err != nil {
			t.Fatalf("Set() 返回错误: %v", err)
		}
		if got, want := setJSON.GetStringSlice("list"), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
			t.Errorf("GetStringSlice(list) = %#v, 期望 %#v", got, want)
		}
	})
}

func TestExists(t *testing.T) {
	j := newTestJSON(t)
	tests := []struct {
		path string
		want bool
	}{
		{path: "", want: true},
		{path: "name", want: true},
		{path: "address", want: true},
		{path: "address.city", want: true},
		{path: "users.0", want: true},
		{path: "users.1.name", want: true},
		{path: "empty", want: true},
		{path: "missing", want: false},
		{path: "users.2", want: false},
		{path: "users.x", want: false},
		{path: "name.x", want: false},
		{path: "address.city.x", want: false},
	}
	for _, tt := range tests {
		if got := j.Exists(tt.path); got != tt.want {
			t.Errorf("Exists(%q) = %v, 期望 %v", tt.path, got, tt.want)
		}
	}

	t.Run("nil 接收者", func(t *testing.T) {
		var nilJSON *Json
		if nilJSON.Exists("a") {
			t.Error("nilJson.Exists(a) = true, 期望 false")
		}
	})
}

func TestSet(t *testing.T) {
	t.Run("新建与覆盖", func(t *testing.T) {
		j, err := NewString(`{"a":{"b":1},"num":1}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := j.Set("a.c", 2); err != nil {
			t.Fatalf("Set(a.c) 返回错误: %v", err)
		}
		if got := j.GetInt("a.c"); got != 2 {
			t.Errorf("GetInt(a.c) = %d, 期望 2", got)
		}
		if err := j.Set("a.b", 9); err != nil {
			t.Fatalf("Set(a.b) 返回错误: %v", err)
		}
		if got := j.GetInt("a.b"); got != 9 {
			t.Errorf("覆盖后 GetInt(a.b) = %d, 期望 9", got)
		}
		if err := j.Set("num", 7); err != nil {
			t.Fatalf("Set(num) 返回错误: %v", err)
		}
		if got := j.GetInt("num"); got != 7 {
			t.Errorf("覆盖后 GetInt(num) = %d, 期望 7", got)
		}
	})

	t.Run("自动创建中间对象", func(t *testing.T) {
		j, err := NewString(`{"a":null}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := j.Set("a.b.c", "deep"); err != nil {
			t.Fatalf("Set(a.b.c) 返回错误: %v", err)
		}
		if got := j.GetString("a.b.c"); got != "deep" {
			t.Errorf("GetString(a.b.c) = %q, 期望 deep", got)
		}
		if err := j.Set("x.y", true); err != nil {
			t.Fatalf("Set(x.y) 返回错误: %v", err)
		}
		if !j.GetBool("x.y") {
			t.Error("GetBool(x.y) = false, 期望 true")
		}
	})

	t.Run("数组下标不支持写入", func(t *testing.T) {
		j, err := NewString(`{"list":[1,2],"num":1}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := j.Set("list.0", 5); err == nil {
			t.Error("Set(list.0) 未返回错误")
		}
		if err := j.Set("list.0.x", 5); err == nil {
			t.Error("Set(list.0.x) 未返回错误")
		}
		if err := j.Set("num.x", 5); err == nil {
			t.Error("Set(num.x) 未返回错误")
		}
		if err := j.Set("", 5); err == nil {
			t.Error("Set(\"\") 未返回错误")
		}
		if got := j.GetInt("list.0"); got != 1 {
			t.Errorf("失败的 Set 改变了数据: GetInt(list.0) = %d, 期望 1", got)
		}
	})

	t.Run("根节点不是对象", func(t *testing.T) {
		j, err := NewString(`[1,2,3]`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := j.Set("a", 1); err == nil {
			t.Error("根节点为数组时 Set(a) 未返回错误")
		}
	})

	t.Run("nil 接收者", func(t *testing.T) {
		var nilJSON *Json
		if err := nilJSON.Set("a", 1); err == nil {
			t.Error("nilJson.Set(a) 未返回错误")
		}
	})
}

func TestRemove(t *testing.T) {
	j, err := NewString(`{"a":{"b":1,"c":2},"list":[{"id":1},{"id":2}]}`)
	if err != nil {
		t.Fatalf("NewString() 返回错误: %v", err)
	}

	if !j.Remove("a.b") {
		t.Error("Remove(a.b) = false, 期望 true")
	}
	if j.Exists("a.b") {
		t.Error("删除后 Exists(a.b) = true, 期望 false")
	}
	if !j.Exists("a.c") {
		t.Error("删除 a.b 影响了 a.c")
	}
	if j.Remove("a.b") {
		t.Error("重复 Remove(a.b) = true, 期望 false")
	}
	if j.Remove("missing") {
		t.Error("Remove(missing) = true, 期望 false")
	}
	if j.Remove("") {
		t.Error("Remove(\"\") = true, 期望 false")
	}

	if !j.Remove("list.0") {
		t.Error("Remove(list.0) = false, 期望 true")
	}
	if got := j.GetInt("list.0.id"); got != 2 {
		t.Errorf("删除数组元素后 GetInt(list.0.id) = %d, 期望 2", got)
	}
	list, ok := j.Get("list").([]any)
	if !ok || len(list) != 1 {
		t.Errorf("删除数组元素后 list = %#v, 期望长度 1 的数组", j.Get("list"))
	}

	t.Run("根节点数组", func(t *testing.T) {
		arrayJSON, err := NewString(`[1,2,3]`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if !arrayJSON.Remove("1") {
			t.Error("Remove(1) = false, 期望 true")
		}
		if got := arrayJSON.GetInt("1"); got != 3 {
			t.Errorf("删除后 GetInt(1) = %d, 期望 3", got)
		}
		if arrayJSON.Exists("2") {
			t.Error("删除后 Exists(2) = true, 期望 false")
		}
	})

	t.Run("穿过标量", func(t *testing.T) {
		scalarJSON, err := NewString(`{"a":1}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if scalarJSON.Remove("a.b") {
			t.Error("Remove(a.b) = true, 期望 false")
		}
		if got := scalarJSON.GetInt("a"); got != 1 {
			t.Errorf("失败的 Remove 改变了数据: GetInt(a) = %d, 期望 1", got)
		}
	})
}

func TestToBytesAndToString(t *testing.T) {
	j := newTestJSON(t)

	data, err := j.ToBytes()
	if err != nil {
		t.Fatalf("ToBytes() 返回错误: %v", err)
	}
	if !strings.Contains(string(data), "9007199254740993") {
		t.Errorf("ToBytes() 结果未保留大整数: %s", data)
	}

	parsed, err := New(data)
	if err != nil {
		t.Fatalf("重新解析 ToBytes() 结果失败: %v", err)
	}
	if got := parsed.GetString("users.1.name"); got != "bob" {
		t.Errorf("往返后 GetString(users.1.name) = %q, 期望 bob", got)
	}
	if got := parsed.GetInt("age"); got != 12 {
		t.Errorf("往返后 GetInt(age) = %d, 期望 12", got)
	}
	if got, want := parsed.GetStringSlice("tags"), []string{"go", "json", "json"}; !reflect.DeepEqual(got, want) {
		t.Errorf("往返后 GetStringSlice(tags) = %#v, 期望 %#v", got, want)
	}
	if got := parsed.GetFloat64("price"); got != 12.5 {
		t.Errorf("往返后 GetFloat64(price) = %v, 期望 12.5", got)
	}
	if got := parsed.GetInt64("big"); got != 9007199254740993 {
		t.Errorf("往返后 GetInt64(big) = %d, 期望 9007199254740993", got)
	}

	t.Run("ToString 与 ToBytes 一致", func(t *testing.T) {
		if got, want := j.ToString(), string(data); got != want {
			t.Errorf("ToString() = %q, 期望 %q", got, want)
		}
		reparsed, err := NewString(j.ToString())
		if err != nil {
			t.Fatalf("解析 ToString() 结果失败: %v", err)
		}
		if got := reparsed.GetBool("active"); !got {
			t.Error("往返后 GetBool(active) = false, 期望 true")
		}
	})

	t.Run("Set 之后编码", func(t *testing.T) {
		setJSON, err := NewString(`{"a":1}`)
		if err != nil {
			t.Fatalf("NewString() 返回错误: %v", err)
		}
		if err := setJSON.Set("b.c", "x"); err != nil {
			t.Fatalf("Set() 返回错误: %v", err)
		}
		reparsed, err := NewString(setJSON.ToString())
		if err != nil {
			t.Fatalf("解析 ToString() 结果失败: %v", err)
		}
		if got := reparsed.GetString("b.c"); got != "x" {
			t.Errorf("往返后 GetString(b.c) = %q, 期望 x", got)
		}
		if got := reparsed.GetInt("a"); got != 1 {
			t.Errorf("往返后 GetInt(a) = %d, 期望 1", got)
		}
	})

	t.Run("nil 接收者", func(t *testing.T) {
		var nilJSON *Json
		if _, err := nilJSON.ToBytes(); err == nil {
			t.Error("nilJson.ToBytes() 未返回错误")
		}
		if got := nilJSON.ToString(); got != "" {
			t.Errorf("nilJson.ToString() = %q, 期望空字符串", got)
		}
	})
}

func TestNullRoot(t *testing.T) {
	j, err := NewString(`null`)
	if err != nil {
		t.Fatalf("NewString(null) 返回错误: %v", err)
	}
	if got := j.Get(""); got != nil {
		t.Errorf("Get(\"\") = %#v, 期望 nil", got)
	}
	if !j.Exists("") {
		t.Error("Exists(\"\") = false, 期望 true")
	}
	if j.Exists("a") {
		t.Error("Exists(a) = true, 期望 false")
	}
	if got := j.ToString(); got != "null" {
		t.Errorf("ToString() = %q, 期望 null", got)
	}
}
