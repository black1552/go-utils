package utils

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadWriteAppendFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "a.txt")

	if err := WriteFile(path, []byte("hello")); err != nil {
		t.Fatalf("WriteFile 失败: %v", err)
	}
	text, err := ReadTextFile(path)
	if err != nil || text != "hello" {
		t.Fatalf("ReadTextFile = %q, %v", text, err)
	}
	data, err := ReadFile(path)
	if err != nil || string(data) != "hello" {
		t.Fatalf("ReadFile = %q, %v", data, err)
	}

	if err := AppendFile(path, []byte(" world")); err != nil {
		t.Fatalf("AppendFile 失败: %v", err)
	}
	text, _ = ReadTextFile(path)
	if text != "hello world" {
		t.Fatalf("追加后内容 = %q", text)
	}

	if _, err := ReadFile(filepath.Join(dir, "not-exist.txt")); err == nil {
		t.Error("读取不存在的文件应返回错误")
	}
}

func TestReadLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lines.txt")
	if err := WriteFile(path, []byte("a\r\nb\r\n\r\n")); err != nil {
		t.Fatalf("WriteFile 失败: %v", err)
	}
	lines, err := ReadLines(path)
	if err != nil {
		t.Fatalf("ReadLines 失败: %v", err)
	}
	if !reflect.DeepEqual(lines, []string{"a", "b"}) {
		t.Fatalf("ReadLines = %v", lines)
	}

	empty := filepath.Join(dir, "empty.txt")
	if err := WriteFile(empty, nil); err != nil {
		t.Fatalf("WriteFile 失败: %v", err)
	}
	if lines, err := ReadLines(empty); err != nil || len(lines) != 0 {
		t.Fatalf("空文件 ReadLines = %v, %v", lines, err)
	}
}

func TestCopyAndCopyDir(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	if err := Mkdir(filepath.Join(src, "nested")); err != nil {
		t.Fatalf("Mkdir 失败: %v", err)
	}
	if err := WriteFile(filepath.Join(src, "a.txt"), []byte("A")); err != nil {
		t.Fatalf("WriteFile 失败: %v", err)
	}
	if err := WriteFile(filepath.Join(src, "nested", "b.txt"), []byte("B")); err != nil {
		t.Fatalf("WriteFile 失败: %v", err)
	}

	dstFile := filepath.Join(dir, "copy", "a.txt")
	if err := Copy(filepath.Join(src, "a.txt"), dstFile); err != nil {
		t.Fatalf("Copy 失败: %v", err)
	}
	if data, err := ReadFile(dstFile); err != nil || string(data) != "A" {
		t.Fatalf("Copy 结果 = %q, %v", data, err)
	}

	dstDir := filepath.Join(dir, "dst")
	if err := CopyDir(src, dstDir); err != nil {
		t.Fatalf("CopyDir 失败: %v", err)
	}
	nested, err := ReadFile(filepath.Join(dstDir, "nested", "b.txt"))
	if err != nil || string(nested) != "B" {
		t.Fatalf("CopyDir 嵌套文件 = %q, %v", nested, err)
	}

	if err := CopyDir(filepath.Join(src, "a.txt"), filepath.Join(dir, "x")); err == nil {
		t.Error("CopyDir 源为文件时应返回错误")
	}
}

func TestWriteFileCreatesParentDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a", "b", "c.txt")
	if err := WriteFile(path, []byte("ok")); err != nil {
		t.Fatalf("WriteFile 创建父目录失败: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("文件不存在: %v", err)
	}
}
