// Package spath 提供命令与文件的路径查找工具。
package spath

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/black1552/go-utils/os/env"
	"github.com/black1552/go-utils/os/proc"
)

// Search 按“当前工作目录 → 可执行文件所在目录 → PATH”的顺序查找命令或文件，
// 返回第一个匹配项的绝对路径；未找到时返回错误。
//
// 示例：
//
//	path, err := spath.Search("go") // 找到时返回绝对路径，如 "/usr/local/go/bin/go"
func Search(name string) (string, error) {
	dirs := make([]string, 0, 4)
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	if exe := proc.ExecPath(); exe != "" {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, filepath.SplitList(env.Get("PATH"))...)
	return SearchInDirs(name, dirs...)
}

// SearchInDirs 在指定目录列表中查找命令或文件，返回第一个匹配项的绝对路径。
//
// 名称包含路径分隔符时按路径处理；Windows 下会自动尝试 PATHEXT 中的扩展名。
//
// 示例：
//
//	path, err := spath.SearchInDirs("go", "/usr/local/bin", "/usr/bin")
func SearchInDirs(name string, dirs ...string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("spath.SearchInDirs: 文件名不能为空")
	}
	// 绝对路径或带分隔符的相对路径直接检查。
	if filepath.IsAbs(name) {
		if path, ok := sysExecutablePath(name); ok {
			return path, nil
		}
		return "", fmt.Errorf("未找到命令或文件：%s", name)
	}
	if strings.ContainsAny(name, `/\`) {
		if abs, err := filepath.Abs(name); err == nil {
			if path, ok := sysExecutablePath(abs); ok {
				return path, nil
			}
		}
		return "", fmt.Errorf("未找到命令或文件：%s", name)
	}

	candidates := []string{name}
	// Windows 下按 PATHEXT 依次补充扩展名。
	if runtime.GOOS == "windows" && filepath.Ext(name) == "" {
		for _, ext := range strings.Split(os.Getenv("PATHEXT"), ";") {
			ext = strings.TrimSpace(ext)
			if ext != "" {
				candidates = append(candidates, name+strings.ToLower(ext))
			}
		}
	}

	for _, dir := range dirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		for _, candidate := range candidates {
			if path, ok := sysExecutablePath(filepath.Join(dir, candidate)); ok {
				return path, nil
			}
		}
	}
	return "", fmt.Errorf("未找到命令或文件：%s", name)
}

// sysExecutablePath 判断路径是否为可执行文件，返回绝对路径。
func sysExecutablePath(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return "", false
	}
	// Windows 以扩展名区分可执行文件，这里只要求是普通文件。
	if runtime.GOOS != "windows" && info.Mode()&0111 == 0 {
		return "", false
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return path, true
	}
	return abs, true
}
