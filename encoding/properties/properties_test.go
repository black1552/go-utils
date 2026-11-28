package properties_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/black1552/go-utils/encoding/properties"
)

// sampleProperties 是涵盖注释、空行、两种分隔符与特殊字符的示例配置。
const sampleProperties = `# 井号注释
! 感叹号注释
host = localhost
port: 8080
name = 示例应用
url = http://example.com/path#fragment
`

// TestParse 验证两种分隔符、首尾空白去除与注释跳过。
func TestParse(t *testing.T) {
	values, err := properties.Parse(sampleProperties)
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}

	want := map[string]string{
		"host": "localhost",
		"port": "8080", // 冒号分隔
		"name": "示例应用",
		"url":  "http://example.com/path#fragment", // 值中的 # 不是注释
	}
	if !reflect.DeepEqual(values, want) {
		t.Errorf("Parse 结果 = %#v，期望 %#v", values, want)
	}
	if _, ok := values["# 井号注释"]; ok {
		t.Error("注释被错误解析为键值")
	}
}

// TestParseCommentsAndBlankLines 验证纯注释与空行内容返回空映射而非 nil。
func TestParseCommentsAndBlankLines(t *testing.T) {
	values, err := properties.Parse("# 注释\n\n! 另一种注释\n   \n")
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}
	if values == nil {
		t.Fatal("Parse 返回了 nil 映射，期望空映射")
	}
	if len(values) != 0 {
		t.Errorf("Parse 结果 = %#v，期望空映射", values)
	}
}

// TestDuplicateKeyOverride 验证重复键以后者为准，两种分隔符可混用。
func TestDuplicateKeyOverride(t *testing.T) {
	values, err := properties.Parse("k = first\nk: second\nk=third\n")
	if err != nil {
		t.Fatalf("Parse 返回错误：%v", err)
	}
	if got := values["k"]; got != "third" {
		t.Errorf("重复键未覆盖：values[%q] = %q，期望 %q", "k", got, "third")
	}
	if len(values) != 1 {
		t.Errorf("重复键产生了多余条目：%#v", values)
	}
}

// TestGetDefault 验证 Get 的默认值语义与空值语义。
func TestGetDefault(t *testing.T) {
	values := map[string]string{"host": "localhost", "empty": ""}

	if got := properties.Get(values, "host"); got != "localhost" {
		t.Errorf("Get(%q) = %q，期望 %q", "host", got, "localhost")
	}
	if got := properties.Get(values, "missing", "fallback"); got != "fallback" {
		t.Errorf("缺失键未返回默认值：Get = %q，期望 %q", got, "fallback")
	}
	if got := properties.Get(values, "missing"); got != "" {
		t.Errorf("缺失键无默认值时 = %q，期望空字符串", got)
	}
	if got := properties.Get(values, "empty", "fallback"); got != "" {
		t.Errorf("空值键 = %q，期望空字符串且不回退默认值", got)
	}
	if got := properties.Get(values, "missing", "first", "second"); got != "first" {
		t.Errorf("多个默认值时 = %q，期望第一个 %q", got, "first")
	}
}

// TestEncodeSorted 验证 Encode 按 key 升序输出且空映射返回空字符串。
func TestEncodeSorted(t *testing.T) {
	values := map[string]string{"b": "2", "a": "1", "c": "3"}
	want := "a=1\nb=2\nc=3\n"
	if got := properties.Encode(values); got != want {
		t.Errorf("Encode(%#v) = %q，期望 %q", values, got, want)
	}

	if got := properties.Encode(nil); got != "" {
		t.Errorf("Encode(nil) = %q，期望空字符串", got)
	}
	if got := properties.Encode(map[string]string{}); got != "" {
		t.Errorf("Encode(空映射) = %q，期望空字符串", got)
	}
}

// TestEncodeRoundTrip 验证 Encode 输出可被 Parse 无损解析。
func TestEncodeRoundTrip(t *testing.T) {
	values := map[string]string{
		"b":     "2",
		"a":     "1",
		"empty": "",
		"url":   "http://example.com/path#fragment",
		"中文键":   "中文值",
	}
	parsed, err := properties.Parse(properties.Encode(values))
	if err != nil {
		t.Fatalf("解析 Encode 结果失败：%v", err)
	}
	if !reflect.DeepEqual(parsed, values) {
		t.Errorf("往返结果 = %#v，期望 %#v", parsed, values)
	}

	// 二次 Encode 结果保持稳定。
	if got, want := properties.Encode(parsed), properties.Encode(values); got != want {
		t.Errorf("二次 Encode 结果不稳定：%q，期望 %q", got, want)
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
		{"无分隔符", "justtext", "第 1 行", "非法配置行"},
		{"等号空键名", "= value", "第 1 行", "键名不能为空"},
		{"冒号空键名", ": value", "第 1 行", "键名不能为空"},
		{"第二行非法", "ok=1\nbad line", "第 2 行", "非法配置行"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := properties.Parse(c.content)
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
	path := filepath.Join(dir, "app.properties")
	if err := os.WriteFile(path, []byte(sampleProperties), 0o644); err != nil {
		t.Fatalf("写入测试文件失败：%v", err)
	}

	values, err := properties.Load(path)
	if err != nil {
		t.Fatalf("Load 返回错误：%v", err)
	}
	if got := properties.Get(values, "host"); got != "localhost" {
		t.Errorf("Load 后 Get(%q) = %q，期望 %q", "host", got, "localhost")
	}

	if _, err := properties.Load(filepath.Join(dir, "missing.properties")); err == nil {
		t.Error("缺失文件未返回错误")
	} else if !strings.Contains(err.Error(), "读取") || !strings.Contains(err.Error(), "失败") {
		t.Errorf("缺失文件错误信息不是中文：%v", err)
	}

	badPath := filepath.Join(dir, "bad.properties")
	if err := os.WriteFile(badPath, []byte("ok=1\nbad line\n"), 0o644); err != nil {
		t.Fatalf("写入非法测试文件失败：%v", err)
	}
	if _, err := properties.Load(badPath); err == nil {
		t.Error("非法内容未返回错误")
	} else if !strings.Contains(err.Error(), "解析") || !strings.Contains(err.Error(), "第 2 行") {
		t.Errorf("非法内容错误信息缺少中文或行号：%v", err)
	}
}
