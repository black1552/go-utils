package ini_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	iniutil "github.com/black1552/go-utils/encoding/ini"
)

// sampleIni 是涵盖注释、空行、根键值、节区与两种分隔符的示例配置。
const sampleIni = `# 全局注释
; 另一种注释
rootKey = rootValue

[server]
host = localhost
port: 8080
timeout = 30s

[database]
host = 127.0.0.1
port: 3306
`

// TestParse 验证节区、根键值、两种分隔符与首尾空白去除。
func TestParse(t *testing.T) {
	ini, err := iniutil.Parse(sampleIni)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}

	cases := []struct {
		section string
		key     string
		want    string
	}{
		{"", "rootKey", "rootValue"},
		{"server", "host", "localhost"},
		{"server", "port", "8080"}, // 冒号分隔
		{"server", "timeout", "30s"},
		{"database", "host", "127.0.0.1"},
		{"database", "port", "3306"},
	}
	for _, c := range cases {
		if got := ini.Get(c.section, c.key); got != c.want {
			t.Errorf("Get(%q, %q) = %q，期望 %q", c.section, c.key, got, c.want)
		}
	}

	wantSections := []string{"database", "server"}
	if got := ini.Sections(); !reflect.DeepEqual(got, wantSections) {
		t.Errorf("Sections() = %#v，期望 %#v", got, wantSections)
	}
}

// TestParseCommentsAndBlankLines 验证注释与空行不会产生配置项。
func TestParseCommentsAndBlankLines(t *testing.T) {
	content := "# 第一行注释\n; 分号注释\n\n[a]\n\n# 节区内注释\nk = v\n\n"
	ini, err := iniutil.Parse(content)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}
	want := map[string]string{"k": "v"}
	if got := ini.Section("a"); !reflect.DeepEqual(got, want) {
		t.Errorf("Section(%q) = %#v，期望 %#v", "a", got, want)
	}
	if got := ini.Get("", "# 第一行注释"); got != "" {
		t.Errorf("注释被错误解析为键值：Get 返回 %q", got)
	}
}

// TestDuplicateKeyOverride 验证重复键与重复节区均合并，后者覆盖前者。
func TestDuplicateKeyOverride(t *testing.T) {
	content := "[a]\nk = first\nk: second\n[a]\nk = third\n"
	ini, err := iniutil.Parse(content)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}
	if got := ini.Get("a", "k"); got != "third" {
		t.Errorf("重复键未覆盖：Get(%q, %q) = %q，期望 %q", "a", "k", got, "third")
	}
	if got := ini.Sections(); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("Sections() = %#v，期望 []string{\"a\"}", got)
	}
}

// TestGetDefault 验证 Get 的默认值语义与空值语义。
func TestGetDefault(t *testing.T) {
	ini, err := iniutil.Parse("[a]\nempty=\n")
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}

	if got := ini.Get("a", "missing", "fallback"); got != "fallback" {
		t.Errorf("缺失键未返回默认值：Get = %q，期望 %q", got, "fallback")
	}
	if got := ini.Get("a", "missing"); got != "" {
		t.Errorf("缺失键无默认值时 = %q，期望空字符串", got)
	}
	if got := ini.Get("a", "empty", "fallback"); got != "" {
		t.Errorf("空值键 = %q，期望空字符串且不回退默认值", got)
	}
	if got := ini.Get("a", "missing", "first", "second"); got != "first" {
		t.Errorf("多个默认值时 = %q，期望第一个 %q", got, "first")
	}
}

// TestSectionReturnsCopy 验证 Section 返回副本且缺失节区返回空映射。
func TestSectionReturnsCopy(t *testing.T) {
	ini, err := iniutil.Parse(sampleIni)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}

	server := ini.Section("server")
	server["host"] = "changed"
	server["injected"] = "x"
	delete(server, "port")

	if got := ini.Get("server", "host"); got != "localhost" {
		t.Errorf("修改副本影响了原数据：Get(%q, %q) = %q", "server", "host", got)
	}
	if got := ini.Get("server", "injected"); got != "" {
		t.Errorf("修改副本注入了新键：Get = %q", got)
	}
	if got := ini.Get("server", "port"); got != "8080" {
		t.Errorf("修改副本删除了原键：Get = %q", got)
	}

	missing := ini.Section("missing")
	if missing == nil {
		t.Fatal("缺失节区返回了 nil，期望空映射")
	}
	if len(missing) != 0 {
		t.Errorf("缺失节区返回 %#v，期望空映射", missing)
	}
	missing["x"] = "y" // 空映射也必须是可写的副本

	root := ini.Section("")
	if got := root["rootKey"]; got != "rootValue" {
		t.Errorf("根节区副本 rootKey = %q，期望 %q", got, "rootValue")
	}
}

// TestStringRoundTrip 验证 String 可重新序列化并被 Parse 再次解析。
func TestStringRoundTrip(t *testing.T) {
	ini, err := iniutil.Parse(sampleIni)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}

	text := ini.String()
	for _, want := range []string{"[server]", "[database]", "port=8080", "rootKey=rootValue"} {
		if !strings.Contains(text, want) {
			t.Errorf("String() 结果缺少 %q：\n%s", want, text)
		}
	}

	reparsed, err := iniutil.Parse(text)
	if err != nil {
		t.Fatalf("重新解析 String() 结果失败：%v\n%s", err, text)
	}
	if got, want := reparsed.Section(""), ini.Section(""); !reflect.DeepEqual(got, want) {
		t.Errorf("根节区往返不一致：%#v，期望 %#v", got, want)
	}
	for _, name := range ini.Sections() {
		if got, want := reparsed.Section(name), ini.Section(name); !reflect.DeepEqual(got, want) {
			t.Errorf("节区 %q 往返不一致：%#v，期望 %#v", name, got, want)
		}
	}
	if got := reparsed.String(); got != text {
		t.Errorf("二次序列化结果不稳定：\n%q\n期望：\n%q", got, text)
	}
}

// TestParseEmpty 验证空内容解析为空配置且序列化为空字符串。
func TestParseEmpty(t *testing.T) {
	ini, err := iniutil.Parse("")
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}
	if got := ini.String(); got != "" {
		t.Errorf("空配置 String() = %q，期望空字符串", got)
	}
	if got := ini.Sections(); len(got) != 0 {
		t.Errorf("空配置 Sections() = %#v，期望空切片", got)
	}
}

// TestParseErrors 验证非法行返回带行号的中文错误。
func TestParseErrors(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantLine string
		wantMsg  string
	}{
		{"节区缺少右括号", "[server\nhost = localhost", "第 1 行", "节区格式非法"},
		{"空节区名", "[]", "第 1 行", "节区名不能为空"},
		{"无分隔符", "[a]\nhost localhost", "第 2 行", "非法配置行"},
		{"等号空键名", "[a]\n= value", "第 2 行", "键名不能为空"},
		{"冒号空键名", "[a]\n: value", "第 2 行", "键名不能为空"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := iniutil.Parse(c.content)
			if err == nil {
				t.Fatalf("Parse(%q) 未返回错误", c.content)
			}
			if !strings.Contains(err.Error(), c.wantLine) {
				t.Errorf("错误信息缺少行号 %q：%v", c.wantLine, err)
			}
			if !strings.Contains(err.Error(), c.wantMsg) {
				t.Errorf("错误信息缺少 %q：%v", c.wantMsg, err)
			}
		})
	}
}

// TestLoad 验证文件读取、缺失文件与非法内容的错误处理。
func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.ini")
	if err := os.WriteFile(path, []byte(sampleIni), 0o644); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	ini, err := iniutil.Load(path)
	if err != nil {
		t.Fatalf("Load 返回错误：%v", err)
	}
	if got := ini.Get("server", "host"); got != "localhost" {
		t.Errorf("Load 后 Get(%q, %q) = %q，期望 %q", "server", "host", got, "localhost")
	}

	if _, err := iniutil.Load(filepath.Join(dir, "missing.ini")); err == nil {
		t.Error("缺失文件未返回错误")
	} else if !strings.Contains(err.Error(), "读取") || !strings.Contains(err.Error(), "失败") {
		t.Errorf("缺失文件错误信息不是中文：%v", err)
	}

	badPath := filepath.Join(dir, "bad.ini")
	if err := os.WriteFile(badPath, []byte("[a]\nbad line\n"), 0o644); err != nil {
		t.Fatalf("写入非法测试文件失败：%v", err)
	}
	if _, err := iniutil.Load(badPath); err == nil {
		t.Error("非法内容未返回错误")
	} else if !strings.Contains(err.Error(), "解析") || !strings.Contains(err.Error(), "第 2 行") {
		t.Errorf("非法内容错误信息缺少中文或行号：%v", err)
	}
}
