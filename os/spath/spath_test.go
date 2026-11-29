package spath

import (
	"os"
	"testing"
)

func TestSysSearch(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("无法获取可执行文件路径: %v", err)
	}

	got, err := Search(exe)
	if err != nil {
		t.Fatalf("Search 绝对路径失败: %v", err)
	}
	if got == "" {
		t.Error("Search 返回空路径")
	}

	if _, err := Search("go-utils-test-not-exist"); err == nil {
		t.Error("Search 查找不存在的命令应返回错误")
	}
	if _, err := Search(""); err == nil {
		t.Error("Search 空名称应返回错误")
	}

	if _, err := SearchInDirs(exe, t.TempDir()); err != nil {
		t.Errorf("SearchInDirs 查找绝对路径失败: %v", err)
	}
}
