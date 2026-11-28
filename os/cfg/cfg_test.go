package cfg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig 在 dir 下写入名为 name 的配置文件并返回完整路径。
func writeConfig(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入配置文件 %s 失败: %v", path, err)
	}
	return path
}

func TestNew(t *testing.T) {
	cfg := New()
	if cfg == nil {
		t.Fatal("New() 返回 nil")
	}
	if got := cfg.Get("server.port"); got != nil {
		t.Fatalf("空配置 Get(server.port) = %v, want nil", got)
	}
	if got := cfg.GetString("server.port"); got != "" {
		t.Fatalf("空配置 GetString(server.port) = %q, want \"\"", got)
	}
	if got := cfg.GetInt("server.port"); got != 0 {
		t.Fatalf("空配置 GetInt(server.port) = %d, want 0", got)
	}
	if got := cfg.GetBool("server.debug"); got {
		t.Fatalf("空配置 GetBool(server.debug) = %v, want false", got)
	}
	all := cfg.All()
	if all == nil {
		t.Fatal("空配置 All() 返回 nil，want 非 nil 空映射")
	}
	if len(all) != 0 {
		t.Fatalf("空配置 All() 长度 = %d, want 0", len(all))
	}
}

func TestLoadJSONNestedAndArrayIndex(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.json", `{
		"server": {"host": "localhost", "port": 8080, "debug": true},
		"items": [{"name": "first"}, {"name": "second"}]
	}`)

	cfg, err := LoadJSON(path)
	if err != nil {
		t.Fatalf("LoadJSON() 返回错误: %v", err)
	}

	if got, want := cfg.Get("server.host"), "localhost"; got != want {
		t.Fatalf("Get(server.host) = %v, want %q", got, want)
	}
	if got, want := cfg.GetInt("server.port"), 8080; got != want {
		t.Fatalf("GetInt(server.port) = %d, want %d", got, want)
	}
	if !cfg.GetBool("server.debug") {
		t.Fatal("GetBool(server.debug) = false, want true")
	}
	if got, want := cfg.Get("items.0.name"), "first"; got != want {
		t.Fatalf("Get(items.0.name) = %v, want %q", got, want)
	}
	if got, want := cfg.GetString("items.1.name"), "second"; got != want {
		t.Fatalf("GetString(items.1.name) = %q, want %q", got, want)
	}

	if _, ok := cfg.Get("server").(map[string]any); !ok {
		t.Fatalf("Get(server) 类型 = %T, want map[string]any", cfg.Get("server"))
	}
	items, ok := cfg.Get("items").([]any)
	if !ok {
		t.Fatalf("Get(items) 类型 = %T, want []any", cfg.Get("items"))
	}
	if len(items) != 2 {
		t.Fatalf("Get(items) 长度 = %d, want 2", len(items))
	}
	if _, ok := cfg.Get("items.1").(map[string]any); !ok {
		t.Fatalf("Get(items.1) 类型 = %T, want map[string]any", cfg.Get("items.1"))
	}
}

func TestLoadJSONBytesKeepsNumber(t *testing.T) {
	cfg, err := LoadJSONBytes([]byte(`{
		"big": 12345678901234567890,
		"pi": 3.14,
		"count": 42,
		"enabled": false
	}`))
	if err != nil {
		t.Fatalf("LoadJSONBytes() 返回错误: %v", err)
	}

	// 开启 UseNumber 后大整数不会被浮点化，GetString 返回原始数字文本。
	if got, want := cfg.GetString("big"), "12345678901234567890"; got != want {
		t.Fatalf("GetString(big) = %q, want %q", got, want)
	}
	if got, want := cfg.GetString("pi"), "3.14"; got != want {
		t.Fatalf("GetString(pi) = %q, want %q", got, want)
	}
	if got, want := cfg.GetInt("count"), 42; got != want {
		t.Fatalf("GetInt(count) = %d, want %d", got, want)
	}
	if cfg.GetBool("enabled") {
		t.Fatal("GetBool(enabled) = true, want false")
	}
}

func TestLoadINISections(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "config.ini", `name=root
server=root-value
[server]
host = localhost
port: 8080
debug=true
[database]
dsn=root:pass@tcp(127.0.0.1:3306)/demo
[log]
file.path=/var/log/app.log
`)

	cfg, err := LoadINI(path)
	if err != nil {
		t.Fatalf("LoadINI() 返回错误: %v", err)
	}

	if got, want := cfg.Get("server.host"), "localhost"; got != want {
		t.Fatalf("Get(server.host) = %v, want %q", got, want)
	}
	if got, want := cfg.Get("server.port"), "8080"; got != want {
		t.Fatalf("Get(server.port) = %v, want %q", got, want)
	}
	if got, want := cfg.GetInt("server.port"), 8080; got != want {
		t.Fatalf("GetInt(server.port) = %d, want %d", got, want)
	}
	if !cfg.GetBool("server.debug") {
		t.Fatal("GetBool(server.debug) = false, want true")
	}
	if got, want := cfg.Get("database.dsn"), "root:pass@tcp(127.0.0.1:3306)/demo"; got != want {
		t.Fatalf("Get(database.dsn) = %v, want %q", got, want)
	}

	// 根键值放在顶层；同名时以节区为准。
	if got, want := cfg.Get("name"), "root"; got != want {
		t.Fatalf("Get(name) = %v, want %q", got, want)
	}
	if _, ok := cfg.Get("server").(map[string]any); !ok {
		t.Fatalf("Get(server) 类型 = %T, want map[string]any（节区优先于同名根键）", cfg.Get("server"))
	}

	// 节区内的键名本身可以包含点。
	if got, want := cfg.Get("log.file.path"), "/var/log/app.log"; got != want {
		t.Fatalf("Get(log.file.path) = %v, want %q", got, want)
	}
	if got := cfg.Get("log.missing"); got != nil {
		t.Fatalf("Get(log.missing) = %v, want nil", got)
	}
}

func TestLoadProperties(t *testing.T) {
	dir := t.TempDir()
	path := writeConfig(t, dir, "app.properties", `app.name=demo
app.version=1.2.3
app.port=9000
app.enabled=true
`)

	cfg, err := LoadProperties(path)
	if err != nil {
		t.Fatalf("LoadProperties() 返回错误: %v", err)
	}

	if got, want := cfg.Get("app.name"), "demo"; got != want {
		t.Fatalf("Get(app.name) = %v, want %q", got, want)
	}
	if got, want := cfg.GetString("app.version"), "1.2.3"; got != want {
		t.Fatalf("GetString(app.version) = %q, want %q", got, want)
	}
	if got, want := cfg.GetInt("app.port"), 9000; got != want {
		t.Fatalf("GetInt(app.port) = %d, want %d", got, want)
	}
	if !cfg.GetBool("app.enabled") {
		t.Fatal("GetBool(app.enabled) = false, want true")
	}
	if got := cfg.Get("app"); got != nil {
		t.Fatalf("Get(app) = %v, want nil（properties 为平铺键值）", got)
	}
	if got := cfg.Get("app.name.first"); got != nil {
		t.Fatalf("Get(app.name.first) = %v, want nil", got)
	}
}

func TestTypeConversions(t *testing.T) {
	cfg, err := LoadJSONBytes([]byte(`{
		"textInt": "42",
		"textBool": "true",
		"textBad": "abc",
		"num": 7,
		"zero": 0,
		"float": 2.5,
		"flag": true,
		"obj": {"a": 1},
		"list": [1, 2]
	}`))
	if err != nil {
		t.Fatalf("LoadJSONBytes() 返回错误: %v", err)
	}

	stringCases := []struct {
		path string
		want string
	}{
		{"textInt", "42"},
		{"textBool", "true"},
		{"num", "7"},
		{"float", "2.5"},
		{"flag", "true"},
		{"textBad", "abc"},
		{"obj", ""},
		{"list", ""},
		{"missing", ""},
	}
	for _, tc := range stringCases {
		if got := cfg.GetString(tc.path); got != tc.want {
			t.Errorf("GetString(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}

	intCases := []struct {
		path string
		want int
	}{
		{"textInt", 42},
		{"num", 7},
		{"float", 2},
		{"zero", 0},
		{"flag", 1},
		{"textBad", 0},
		{"textBool", 0},
		{"obj", 0},
		{"list", 0},
		{"missing", 0},
	}
	for _, tc := range intCases {
		if got := cfg.GetInt(tc.path); got != tc.want {
			t.Errorf("GetInt(%q) = %d, want %d", tc.path, got, tc.want)
		}
	}

	boolCases := []struct {
		path string
		want bool
	}{
		{"flag", true},
		{"textBool", true},
		{"num", true},
		{"zero", false},
		{"float", true},
		{"textBad", false},
		{"textInt", false},
		{"obj", false},
		{"list", false},
		{"missing", false},
	}
	for _, tc := range boolCases {
		if got := cfg.GetBool(tc.path); got != tc.want {
			t.Errorf("GetBool(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestNativeTypeConversions(t *testing.T) {
	// 公开的 Load 函数只会产生 string、json.Number、bool 等类型，
	// 这里直接构造 Config，覆盖 int、float64 等原生类型的类型断言分支。
	cfg := &Config{data: map[string]any{
		"int":     int(42),
		"int64":   int64(7),
		"float":   float64(2.5),
		"float32": float32(1.5),
		"bool":    true,
		"text":    " 15 ",
		"nil":     nil,
	}}

	stringCases := map[string]string{
		"int":     "42",
		"int64":   "7",
		"float":   "2.5",
		"float32": "1.5",
		"bool":    "true",
		"text":    " 15 ",
		"nil":     "",
	}
	for path, want := range stringCases {
		if got := cfg.GetString(path); got != want {
			t.Errorf("GetString(%q) = %q, want %q", path, got, want)
		}
	}

	intCases := map[string]int{"int": 42, "int64": 7, "float": 2, "float32": 1, "text": 15, "nil": 0}
	for path, want := range intCases {
		if got := cfg.GetInt(path); got != want {
			t.Errorf("GetInt(%q) = %d, want %d", path, got, want)
		}
	}

	if !cfg.GetBool("bool") {
		t.Error("GetBool(bool) = false, want true")
	}
	if !cfg.GetBool("float") {
		t.Error("GetBool(float) = false, want true")
	}
	if cfg.GetBool("nil") {
		t.Error("GetBool(nil) = true, want false")
	}
}

func TestGetMissingPath(t *testing.T) {
	cfg, err := LoadJSONBytes([]byte(`{"server": {"host": "localhost"}, "items": [{"name": "first"}]}`))
	if err != nil {
		t.Fatalf("LoadJSONBytes() 返回错误: %v", err)
	}

	for _, path := range []string{
		"",
		" ",
		"server.missing",
		"items.5.name",
		"items.x.name",
		"items.-1.name",
		"server.host.deep",
		"server.",
		"nope",
	} {
		if got := cfg.Get(path); got != nil {
			t.Errorf("Get(%q) = %v, want nil", path, got)
		}
	}
}

func TestNilConfig(t *testing.T) {
	var cfg *Config
	if got := cfg.Get("server.port"); got != nil {
		t.Fatalf("nil 配置 Get() = %v, want nil", got)
	}
	if got := cfg.GetString("server.port"); got != "" {
		t.Fatalf("nil 配置 GetString() = %q, want \"\"", got)
	}
	if got := cfg.GetInt("server.port"); got != 0 {
		t.Fatalf("nil 配置 GetInt() = %d, want 0", got)
	}
	if got := cfg.GetBool("server.debug"); got {
		t.Fatalf("nil 配置 GetBool() = %v, want false", got)
	}
	all := cfg.All()
	if all == nil {
		t.Fatal("nil 配置 All() 返回 nil，want 非 nil 空映射")
	}
	if len(all) != 0 {
		t.Fatalf("nil 配置 All() 长度 = %d, want 0", len(all))
	}
}

func TestAllReturnsCopy(t *testing.T) {
	cfg, err := LoadJSONBytes([]byte(`{"server": {"host": "localhost"}, "items": [{"name": "first"}]}`))
	if err != nil {
		t.Fatalf("LoadJSONBytes() 返回错误: %v", err)
	}

	all := cfg.All()
	if len(all) != 2 {
		t.Fatalf("All() 长度 = %d, want 2", len(all))
	}

	// 修改或删除顶层条目不应影响原配置。
	all["server"] = "changed"
	delete(all, "items")
	if got, want := cfg.Get("server.host"), "localhost"; got != want {
		t.Fatalf("修改 All() 副本后 Get(server.host) = %v, want %q", got, want)
	}
	if got, want := cfg.Get("items.0.name"), "first"; got != want {
		t.Fatalf("删除 All() 副本条目后 Get(items.0.name) = %v, want %q", got, want)
	}

	// 两次 All() 返回相互独立的顶层映射。
	first := cfg.All()
	second := cfg.All()
	first["extra"] = true
	if _, ok := second["extra"]; ok {
		t.Fatal("All() 返回的副本共享了顶层修改")
	}
}

func TestLoadErrors(t *testing.T) {
	dir := t.TempDir()

	if _, err := LoadJSON(filepath.Join(dir, "missing.json")); err == nil {
		t.Fatal("LoadJSON() 读取不存在的文件时未返回错误")
	} else if !strings.Contains(err.Error(), "读取 JSON 文件") {
		t.Fatalf("LoadJSON() 错误信息 = %q, want 包含 \"读取 JSON 文件\"", err)
	}

	invalidJSON := writeConfig(t, dir, "invalid.json", `{"server":`)
	if _, err := LoadJSON(invalidJSON); err == nil {
		t.Fatal("LoadJSON() 解析非法 JSON 时未返回错误")
	} else if !strings.Contains(err.Error(), "解析 JSON 文件") {
		t.Fatalf("LoadJSON() 错误信息 = %q, want 包含 \"解析 JSON 文件\"", err)
	}

	arrayJSON := writeConfig(t, dir, "array.json", `[1, 2, 3]`)
	if _, err := LoadJSON(arrayJSON); err == nil {
		t.Fatal("LoadJSON() 解析顶层数组时未返回错误")
	} else if !strings.Contains(err.Error(), "顶层必须是 JSON 对象") {
		t.Fatalf("LoadJSON() 错误信息 = %q, want 包含 \"顶层必须是 JSON 对象\"", err)
	}

	emptyJSON := writeConfig(t, dir, "empty.json", "")
	if _, err := LoadJSON(emptyJSON); err == nil {
		t.Fatal("LoadJSON() 解析空文件时未返回错误")
	}

	if _, err := LoadJSONBytes(nil); err == nil {
		t.Fatal("LoadJSONBytes(nil) 未返回错误")
	} else if !strings.Contains(err.Error(), "内容为空") {
		t.Fatalf("LoadJSONBytes(nil) 错误信息 = %q, want 包含 \"内容为空\"", err)
	}

	if _, err := LoadJSONBytes([]byte(`{"a": 1} {"b": 2}`)); err == nil {
		t.Fatal("LoadJSONBytes() 解析多余内容时未返回错误")
	} else if !strings.Contains(err.Error(), "多余内容") {
		t.Fatalf("LoadJSONBytes() 错误信息 = %q, want 包含 \"多余内容\"", err)
	}

	if _, err := LoadJSONBytes([]byte(`{"a": 1} tail`)); err == nil {
		t.Fatal("LoadJSONBytes() 解析尾部非法内容时未返回错误")
	} else if !strings.Contains(err.Error(), "尾部存在非法内容") {
		t.Fatalf("LoadJSONBytes() 错误信息 = %q, want 包含 \"尾部存在非法内容\"", err)
	}

	if _, err := LoadINI(filepath.Join(dir, "missing.ini")); err == nil {
		t.Fatal("LoadINI() 读取不存在的文件时未返回错误")
	} else if !strings.Contains(err.Error(), "加载 INI 配置失败") {
		t.Fatalf("LoadINI() 错误信息 = %q, want 包含 \"加载 INI 配置失败\"", err)
	}

	invalidINI := writeConfig(t, dir, "invalid.ini", "[server\nhost=localhost\n")
	if _, err := LoadINI(invalidINI); err == nil {
		t.Fatal("LoadINI() 解析非法 INI 时未返回错误")
	}

	if _, err := LoadProperties(filepath.Join(dir, "missing.properties")); err == nil {
		t.Fatal("LoadProperties() 读取不存在的文件时未返回错误")
	} else if !strings.Contains(err.Error(), "加载 properties 配置失败") {
		t.Fatalf("LoadProperties() 错误信息 = %q, want 包含 \"加载 properties 配置失败\"", err)
	}

	invalidProperties := writeConfig(t, dir, "invalid.properties", "novalue\n")
	if _, err := LoadProperties(invalidProperties); err == nil {
		t.Fatal("LoadProperties() 解析非法 properties 时未返回错误")
	}
}
