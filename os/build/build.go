// Package build 提供构建信息读取工具。
package build

import (
	"runtime"
	"runtime/debug"
)

// BuildData 描述当前二进制的构建信息。
type BuildData struct {
	// GoVersion 是编译使用的 Go 版本。
	GoVersion string
	// Module 是主模块路径。
	Module string
	// Version 是主模块版本，开发构建通常为 (devel)。
	Version string
	// VCSRevision 是构建时的 Git 提交哈希。
	VCSRevision string
	// VCSTime 是构建时的 Git 提交时间。
	VCSTime string
	// VCSModified 表示构建时工作区是否有未提交的修改。
	VCSModified bool
	// Settings 保存其他构建参数，例如 GOOS、GOARCH、CGO_ENABLED。
	Settings map[string]string
}

// BuildInfo 返回当前二进制的构建信息，基于 runtime/debug.ReadBuildInfo 实现。
//
// 对于未启用模块或以非标准方式构建的程序，Module、Version 等字段可能为空。
//
// 示例：
//
//	info := build.BuildInfo()
//	fmt.Println(info.Version, info.VCSRevision) // 开发构建时 Version 通常为 "(devel)"
func BuildInfo() BuildData {
	data := BuildData{
		GoVersion: runtime.Version(),
		Settings:  make(map[string]string),
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return data
	}
	data.GoVersion = info.GoVersion
	data.Module = info.Main.Path
	data.Version = info.Main.Version
	for _, setting := range info.Settings {
		data.Settings[setting.Key] = setting.Value
	}
	data.VCSRevision = data.Settings["vcs.revision"]
	data.VCSTime = data.Settings["vcs.time"]
	data.VCSModified = data.Settings["vcs.modified"] == "true"
	return data
}
