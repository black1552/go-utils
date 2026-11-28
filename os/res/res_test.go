package res

import (
	"errors"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

// newTestFS 构造包含多级目录的测试资源文件系统。
func newTestFS() fstest.MapFS {
	return fstest.MapFS{
		"config/app.yaml":    {Data: []byte("name: demo\n")},
		"config/sub/dir.txt": {Data: []byte("child")},
		"README.md":          {Data: []byte("readme")},
	}
}

func TestGet(t *testing.T) {
	files := newTestFS()

	// 根目录为 config，普通相对路径。
	res := New(files, "config")
	got, err := res.Get("app.yaml")
	if err != nil {
		t.Fatalf("Get(app.yaml) 返回错误: %v", err)
	}
	if string(got) != "name: demo\n" {
		t.Fatalf("Get(app.yaml) = %q，期望 %q", got, "name: demo\n")
	}

	// 根目录为空时按文件系统根读取。
	if got, err = New(files, "").Get("config/app.yaml"); err != nil {
		t.Fatalf("空根目录 Get 返回错误: %v", err)
	}
	if string(got) != "name: demo\n" {
		t.Fatalf("空根目录 Get = %q，期望 %q", got, "name: demo\n")
	}

	// 根目录与资源路径中的前导 / 都应被忽略。
	if _, err = New(files, "/config/").Get("/app.yaml"); err != nil {
		t.Fatalf("带前导斜杠的 Get 返回错误: %v", err)
	}

	// Windows 风格的反斜杠应被统一转换为 /。
	winRoot := strings.ReplaceAll("config/sub", "/", "\\")
	winName := strings.ReplaceAll("dir.txt", "/", "\\")
	if got, err = New(files, winRoot).Get(winName); err != nil {
		t.Fatalf("反斜杠路径 Get 返回错误: %v", err)
	}
	if string(got) != "child" {
		t.Fatalf("反斜杠路径 Get = %q，期望 %q", got, "child")
	}

	// 使用 filepath.Join 得到的系统路径也应可用。
	if _, err = New(files, filepath.Join("config", "sub")).Get(filepath.Join("dir.txt")); err != nil {
		t.Fatalf("系统路径 Get 返回错误: %v", err)
	}

	// 支持读取子目录中的资源。
	if got, err = res.Get("sub/dir.txt"); err != nil {
		t.Fatalf("子目录 Get 返回错误: %v", err)
	}
	if string(got) != "child" {
		t.Fatalf("子目录 Get = %q，期望 %q", got, "child")
	}
}

func TestGetMissing(t *testing.T) {
	res := New(newTestFS(), "config")

	_, err := res.Get("missing.yaml")
	if err == nil {
		t.Fatal("Get 缺失文件应当返回错误")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Get 错误应包装 fs.ErrNotExist，实际为 %v", err)
	}
	if !strings.Contains(err.Error(), "读取资源") {
		t.Fatalf("Get 错误信息应为中文并包含“读取资源”，实际为 %q", err)
	}
	if !strings.Contains(err.Error(), "config/missing.yaml") {
		t.Fatalf("Get 错误信息应包含完整资源路径，实际为 %q", err)
	}

	// 根目录为空时同样报告缺失。
	if _, err = New(newTestFS(), "").Get("nope.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("空根目录 Get 缺失文件错误 = %v，期望包装 fs.ErrNotExist", err)
	}

	// 未初始化的文件系统返回中文错误而不是 panic。
	if _, err = New(nil, "config").Get("app.yaml"); err == nil || !strings.Contains(err.Error(), "未初始化") {
		t.Fatalf("nil 文件系统 Get 错误 = %v，期望包含“未初始化”", err)
	}
}

func TestGetContent(t *testing.T) {
	res := New(newTestFS(), "config")

	got, err := res.GetContent("sub/dir.txt")
	if err != nil {
		t.Fatalf("GetContent 返回错误: %v", err)
	}
	if got != "child" {
		t.Fatalf("GetContent = %q，期望 %q", got, "child")
	}

	_, err = res.GetContent("missing.yaml")
	if err == nil {
		t.Fatal("GetContent 缺失文件应当返回错误")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("GetContent 错误应包装 fs.ErrNotExist，实际为 %v", err)
	}
	if !strings.Contains(err.Error(), "读取资源") {
		t.Fatalf("GetContent 错误信息应为中文并包含“读取资源”，实际为 %q", err)
	}
}

func TestExists(t *testing.T) {
	res := New(newTestFS(), "config")

	if !res.Exists("app.yaml") {
		t.Fatal("Exists(app.yaml) 应当返回 true")
	}
	if !res.Exists("sub") {
		t.Fatal("Exists 对目录应当返回 true")
	}
	if res.Exists("missing.yaml") {
		t.Fatal("Exists 对缺失文件应当返回 false")
	}
	if !New(newTestFS(), "").Exists("README.md") {
		t.Fatal("空根目录 Exists 应当返回 true")
	}
	if New(nil, "config").Exists("app.yaml") {
		t.Fatal("nil 文件系统的 Exists 应当返回 false")
	}
}

func TestList(t *testing.T) {
	res := New(newTestFS(), "config")

	names, err := res.List("")
	if err != nil {
		t.Fatalf("List 返回错误: %v", err)
	}
	want := []string{"app.yaml", "sub"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("List(\"\") = %v，期望 %v", names, want)
	}

	names, err = res.List("sub")
	if err != nil {
		t.Fatalf("List(sub) 返回错误: %v", err)
	}
	if want = []string{"dir.txt"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("List(sub) = %v，期望 %v", names, want)
	}

	// 根目录为空时列出文件系统根目录。
	names, err = New(newTestFS(), "").List("")
	if err != nil {
		t.Fatalf("空根目录 List 返回错误: %v", err)
	}
	if want = []string{"README.md", "config"}; !reflect.DeepEqual(names, want) {
		t.Fatalf("空根目录 List = %v，期望 %v", names, want)
	}

	_, err = res.List("missing")
	if err == nil {
		t.Fatal("List 缺失目录应当返回错误")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("List 错误应包装 fs.ErrNotExist，实际为 %v", err)
	}
	if !strings.Contains(err.Error(), "读取目录") {
		t.Fatalf("List 错误信息应为中文并包含“读取目录”，实际为 %q", err)
	}

	if _, err = New(nil, "config").List(""); err == nil {
		t.Fatal("nil 文件系统 List 应当返回错误")
	}
}
