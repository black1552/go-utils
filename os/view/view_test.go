package view

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// writeTemplate 在 dir 下写入名为 name 的模板文件并返回完整路径。
func writeTemplate(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("写入模板文件 %s 失败: %v", path, err)
	}
	return path
}

func TestNewAndRender(t *testing.T) {
	dir := t.TempDir()
	path := writeTemplate(t, dir, "index.html", "<h1>{{.Title}}</h1>")

	view, err := New(path)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}
	got, err := view.Render("index.html", map[string]any{"Title": "首页"})
	if err != nil {
		t.Fatalf("Render() 返回错误: %v", err)
	}
	if want := "<h1>首页</h1>"; got != want {
		t.Fatalf("Render() = %q, want %q", got, want)
	}
}

func TestNewMultipleFiles(t *testing.T) {
	dir := t.TempDir()
	first := writeTemplate(t, dir, "header.html", "标题：{{.Title}}")
	second := writeTemplate(t, dir, "footer.html", "版权：{{.Year}}")

	view, err := New(first, second)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}

	got, err := view.Render("header.html", map[string]any{"Title": "首页"})
	if err != nil {
		t.Fatalf("Render(header.html) 返回错误: %v", err)
	}
	if want := "标题：首页"; got != want {
		t.Fatalf("Render(header.html) = %q, want %q", got, want)
	}

	got, err = view.Render("footer.html", map[string]any{"Year": 2026})
	if err != nil {
		t.Fatalf("Render(footer.html) 返回错误: %v", err)
	}
	if want := "版权：2026"; got != want {
		t.Fatalf("Render(footer.html) = %q, want %q", got, want)
	}
}

func TestConditionAndRange(t *testing.T) {
	dir := t.TempDir()
	content := "{{.Title}}:{{if .Show}}on{{else}}off{{end}}:{{range $i, $v := .Items}}{{$i}}={{$v}};{{end}}"
	path := writeTemplate(t, dir, "list.html", content)

	view, err := New(path)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}

	got, err := view.Render("list.html", map[string]any{
		"Title": "列表",
		"Show":  true,
		"Items": []string{"a", "b"},
	})
	if err != nil {
		t.Fatalf("Render() 返回错误: %v", err)
	}
	if want := "列表:on:0=a;1=b;"; got != want {
		t.Fatalf("Render() = %q, want %q", got, want)
	}

	got, err = view.Render("list.html", map[string]any{
		"Title": "空列表",
		"Show":  false,
		"Items": []string{},
	})
	if err != nil {
		t.Fatalf("Render() 返回错误: %v", err)
	}
	if want := "空列表:off:"; got != want {
		t.Fatalf("Render() = %q, want %q", got, want)
	}
}

func TestRenderTo(t *testing.T) {
	dir := t.TempDir()
	path := writeTemplate(t, dir, "hello.html", "你好，{{.Name}}！")

	view, err := New(path)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}

	var buffer bytes.Buffer
	if err := view.RenderTo(&buffer, "hello.html", map[string]any{"Name": "张三"}); err != nil {
		t.Fatalf("RenderTo() 返回错误: %v", err)
	}
	if want := "你好，张三！"; buffer.String() != want {
		t.Fatalf("RenderTo() 写入 %q, want %q", buffer.String(), want)
	}
}

func TestMissingTemplate(t *testing.T) {
	dir := t.TempDir()
	path := writeTemplate(t, dir, "index.html", "{{.Title}}")

	view, err := New(path)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}

	got, err := view.Render("missing.html", nil)
	if err == nil {
		t.Fatal("Render(不存在的模板) 应返回错误")
	}
	if got != "" {
		t.Fatalf("Render(不存在的模板) = %q, want 空字符串", got)
	}
	if !strings.Contains(err.Error(), "不存在") {
		t.Fatalf("错误信息应说明模板不存在, got %q", err.Error())
	}

	var buffer bytes.Buffer
	if err := view.RenderTo(&buffer, "missing.html", nil); err == nil {
		t.Fatal("RenderTo(不存在的模板) 应返回错误")
	}
}

func TestParseInline(t *testing.T) {
	view, err := Parse("greeting", "你好，{{.Name}}！")
	if err != nil {
		t.Fatalf("Parse() 返回错误: %v", err)
	}

	got, err := view.Render("greeting", map[string]any{"Name": "李四"})
	if err != nil {
		t.Fatalf("Render() 返回错误: %v", err)
	}
	if want := "你好，李四！"; got != want {
		t.Fatalf("Render() = %q, want %q", got, want)
	}

	// Parse 中定义的关联模板也可以通过名称渲染。
	view, err = Parse("page", `{{define "item"}}[{{.}}]{{end}}`)
	if err != nil {
		t.Fatalf("Parse() 返回错误: %v", err)
	}
	got, err = view.Render("item", "内容")
	if err != nil {
		t.Fatalf("Render(item) 返回错误: %v", err)
	}
	if want := "[内容]"; got != want {
		t.Fatalf("Render(item) = %q, want %q", got, want)
	}
}

func TestParseSyntaxError(t *testing.T) {
	view, err := Parse("broken", "{{if .Show}}缺少结束标记")
	if err == nil {
		t.Fatal("Parse(语法错误) 应返回错误")
	}
	if view != nil {
		t.Fatal("Parse(语法错误) 应返回 nil 视图")
	}
	if !strings.Contains(err.Error(), "解析模板") {
		t.Fatalf("错误信息应说明解析失败, got %q", err.Error())
	}
}

func TestNewMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.html")

	view, err := New(path)
	if err == nil {
		t.Fatal("New(不存在的文件) 应返回错误")
	}
	if view != nil {
		t.Fatal("New(不存在的文件) 应返回 nil 视图")
	}
	if !strings.Contains(err.Error(), "解析模板文件失败") {
		t.Fatalf("错误信息应说明模板文件解析失败, got %q", err.Error())
	}
}

func TestRenderExecuteError(t *testing.T) {
	dir := t.TempDir()
	path := writeTemplate(t, dir, "bad_field.html", "{{.Name.First}}")

	view, err := New(path)
	if err != nil {
		t.Fatalf("New() 返回错误: %v", err)
	}

	got, err := view.Render("bad_field.html", map[string]any{"Name": "张三"})
	if err == nil {
		t.Fatal("访问字符串字段的嵌套属性应返回错误")
	}
	if got != "" {
		t.Fatalf("Render() = %q, want 空字符串", got)
	}
	if !strings.Contains(err.Error(), "渲染模板") {
		t.Fatalf("错误信息应说明渲染失败, got %q", err.Error())
	}
}

func TestZeroViewAndNilWriter(t *testing.T) {
	var zero View
	if _, err := zero.Render("index.html", nil); err == nil {
		t.Fatal("未初始化视图 Render() 应返回错误")
	}

	view, err := Parse("hello", "hi")
	if err != nil {
		t.Fatalf("Parse() 返回错误: %v", err)
	}
	if err := view.RenderTo(nil, "hello", nil); err == nil {
		t.Fatal("RenderTo(nil) 应返回错误")
	}
}

func TestConcurrentRender(t *testing.T) {
	view, err := Parse("greeting", "{{.Name}}-{{.Index}}")
	if err != nil {
		t.Fatalf("Parse() 返回错误: %v", err)
	}

	const workers = 50
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got, err := view.Render("greeting", map[string]any{"Name": "并发", "Index": i})
			if err != nil {
				t.Errorf("并发 Render() 返回错误: %v", err)
				return
			}
			if !strings.HasPrefix(got, "并发-") {
				t.Errorf("并发 Render() = %q, want 前缀 并发-", got)
			}
		}(i)
	}
	wg.Wait()
}
