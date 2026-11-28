package utils

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

// 本文件提供系统相关的工具函数，全部基于 Go 标准库实现，不依赖第三方库。
//
// 内容涵盖与 GoFrame 系统组件对应的能力：
//   - genv：环境变量读写与筛选；
//   - gproc：进程信息、Shell 命令执行、信号监听；
//   - gspath：命令与文件的路径查找；
//   - gbuild：构建信息读取。
//
// 为便于分组与避免与业务代码重名，所有导出函数统一使用 Sys 前缀。

// ---------- 环境变量 ----------

// SysEnv 获取指定环境变量的值。
//
// 环境变量不存在时返回可选参数 def 的第一个值；未提供 def 时返回空字符串。
// 若变量存在但值为空，同样返回空字符串（与 os.LookupEnv 的行为区分开）。
//
// 示例：
//
//	mode := utils.SysEnv("GIN_MODE", "debug") // 未设置时返回 "debug"
func SysEnv(key string, def ...string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// SysSetEnv 设置环境变量。
//
// 示例：
//
//	err := utils.SysSetEnv("APP_ENV", "prod")
func SysSetEnv(key, value string) error {
	return os.Setenv(key, value)
}

// SysUnsetEnv 取消一个或多个环境变量，遇到第一个错误时立即返回。
//
// 示例：
//
//	err := utils.SysUnsetEnv("APP_ENV", "APP_DEBUG")
func SysUnsetEnv(keys ...string) error {
	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			return err
		}
	}
	return nil
}

// SysEnvContains 判断指定环境变量是否存在（值可以为空）。
//
// 示例：
//
//	ok := utils.SysEnvContains("GIN_MODE") // 变量存在但值为空时同样为 true
func SysEnvContains(key string) bool {
	_, ok := os.LookupEnv(key)
	return ok
}

// SysEnvAll 返回当前进程的全部环境变量，元素格式为 "KEY=VALUE"。
//
// 示例：
//
//	envs := utils.SysEnvAll() // 每个元素形如 "PATH=/usr/local/bin"
func SysEnvAll() []string {
	return os.Environ()
}

// SysEnvMap 返回当前进程的全部环境变量（键值对形式）。
//
// 注意：Windows 下环境变量名不区分大小写，这里保留原始大小写。
//
// 示例：
//
//	env := utils.SysEnvMap()
//	path := env["PATH"]
func SysEnvMap() map[string]string {
	pairs := os.Environ()
	result := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		key, value, _ := strings.Cut(pair, "=")
		result[key] = value
	}
	return result
}

// SysEnvFilter 返回名称以 prefix 开头的环境变量键值对；prefix 为空时返回全部。
//
// 示例：
//
//	appEnv := utils.SysEnvFilter("APP_") // 仅返回 APP_ 开头的变量
func SysEnvFilter(prefix string) map[string]string {
	all := SysEnvMap()
	if prefix == "" {
		return all
	}
	result := make(map[string]string)
	for key, value := range all {
		if strings.HasPrefix(key, prefix) {
			result[key] = value
		}
	}
	return result
}

// ---------- 系统信息 ----------

// SysHostname 返回当前主机名，获取失败时返回空字符串。
//
// 示例：
//
//	hostname := utils.SysHostname() // 例如 "my-laptop"
func SysHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	return hostname
}

// SysUsername 返回当前登录用户名。
//
// 优先使用 os/user 的结果；获取失败时依次回退到 USER、USERNAME 环境变量。
//
// 示例：
//
//	username := utils.SysUsername() // 例如 "root" 或 "Administrator"
func SysUsername() string {
	if current, err := user.Current(); err == nil && current.Username != "" {
		return current.Username
	}
	if value := os.Getenv("USER"); value != "" {
		return value
	}
	return os.Getenv("USERNAME")
}

// SysHomeDir 返回当前用户的主目录，获取失败时返回空字符串。
//
// 示例：
//
//	home := utils.SysHomeDir() // 例如 "/home/user" 或 "C:\Users\user"
func SysHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// SysTempDir 返回当前系统的临时目录路径。
//
// 示例：
//
//	temp := utils.SysTempDir() // 例如 "/tmp"
func SysTempDir() string {
	return os.TempDir()
}

// SysNumCPU 返回当前机器的逻辑 CPU 数量。
//
// 示例：
//
//	workers := utils.SysNumCPU() // 例如 8
func SysNumCPU() int {
	return runtime.NumCPU()
}

// SysOS 返回当前运行的操作系统，例如 windows、linux、darwin。
//
// 示例：
//
//	osName := utils.SysOS() // 例如 "windows"
func SysOS() string {
	return runtime.GOOS
}

// SysArch 返回当前运行的 CPU 架构，例如 amd64、arm64。
//
// 示例：
//
//	arch := utils.SysArch() // 例如 "amd64"
func SysArch() string {
	return runtime.GOARCH
}

// SysIsWindows 判断程序是否运行在 Windows 上。
//
// 示例：
//
//	isWindows := utils.SysIsWindows()
func SysIsWindows() bool {
	return runtime.GOOS == "windows"
}

// SysIsLinux 判断程序是否运行在 Linux 上。
//
// 示例：
//
//	isLinux := utils.SysIsLinux()
func SysIsLinux() bool {
	return runtime.GOOS == "linux"
}

// SysIsMac 判断程序是否运行在 macOS（darwin）上。
//
// 示例：
//
//	isMac := utils.SysIsMac()
func SysIsMac() bool {
	return runtime.GOOS == "darwin"
}

// SysIsAmd64 判断程序是否运行在 amd64（x86-64）架构上。
//
// 示例：
//
//	isAmd64 := utils.SysIsAmd64()
func SysIsAmd64() bool {
	return runtime.GOARCH == "amd64"
}

// SysIsArm64 判断程序是否运行在 arm64 架构上。
//
// 示例：
//
//	isArm64 := utils.SysIsArm64()
func SysIsArm64() bool {
	return runtime.GOARCH == "arm64"
}

// SysPid 返回当前进程的进程 ID。
//
// 示例：
//
//	pid := utils.SysPid() // 例如 12345
func SysPid() int {
	return os.Getpid()
}

// SysPPid 返回当前进程的父进程 ID。
//
// 示例：
//
//	ppid := utils.SysPPid()
func SysPPid() int {
	return os.Getppid()
}

// SysExecPath 返回当前可执行文件的绝对路径，获取失败时返回空字符串。
//
// 示例：
//
//	exe := utils.SysExecPath() // 例如 "/app/server"
func SysExecPath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

// SysArgs 返回当前进程的命令行参数（不含程序名，即 os.Args[1:]）。
//
// 示例：
//
//	args := utils.SysArgs() // 例如启动命令为 ./app -env=prod 时得到 ["-env=prod"]
func SysArgs() []string {
	return os.Args[1:]
}

// ---------- 命令执行 ----------

// SysShell 通过系统默认 Shell 执行命令，返回合并后的标准输出与标准错误。
//
// Windows 使用 cmd /C，其他系统使用 /bin/sh -c。
// 注意：命令会经过 Shell 解析，命令内容来自外部输入时需自行防范注入风险。
//
// 示例：
//
//	out, err := utils.SysShell("go version") // out 为合并后的输出，已去除首尾空白
func SysShell(command string) (string, error) {
	return sysCombinedOutput(sysShellCommand(command))
}

// SysShellRun 通过系统默认 Shell 执行命令，忽略输出，仅返回错误。
//
// 示例：
//
//	err := utils.SysShellRun("go mod tidy") // 只关心命令是否执行成功
func SysShellRun(command string) error {
	_, err := SysShell(command)
	return err
}

// SysShellWithTimeout 在指定超时时间内通过系统默认 Shell 执行命令。
//
// 超时后进程会被强制结束，返回的错误中带有“执行命令超时”提示。
//
// 示例：
//
//	out, err := utils.SysShellWithTimeout(5*time.Second, "go version")
func SysShellWithTimeout(timeout time.Duration, command string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return sysCombinedOutputWithContext(ctx, timeout, sysShellCommandContext(ctx, command))
}

// SysRun 直接执行指定程序（不经过 Shell），返回合并后的输出。
//
// 示例：
//
//	out, err := utils.SysRun("go", "version") // 参数不会经过 Shell 解析
func SysRun(name string, args ...string) (string, error) {
	return sysCombinedOutput(exec.Command(name, args...))
}

// SysRunInDir 在指定工作目录下直接执行程序，返回合并后的输出。
//
// 示例：
//
//	out, err := utils.SysRunInDir("/path/to/repo", "git", "status", "--short")
func SysRunInDir(dir, name string, args ...string) (string, error) {
	command := exec.Command(name, args...)
	command.Dir = dir
	return sysCombinedOutput(command)
}

// SysRunWithTimeout 在指定超时时间内直接执行程序，返回合并后的输出。
//
// 超时后进程会被强制结束，返回的错误中带有“执行命令超时”提示。
//
// 示例：
//
//	out, err := utils.SysRunWithTimeout(3*time.Second, "go", "version")
func SysRunWithTimeout(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return sysCombinedOutputWithContext(ctx, timeout, exec.CommandContext(ctx, name, args...))
}

// sysShellCommand 构造通过系统 Shell 执行的命令。
func sysShellCommand(command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("cmd", "/C", command)
	}
	return exec.Command("/bin/sh", "-c", command)
}

// sysShellCommandContext 构造带上下文的 Shell 命令。
func sysShellCommandContext(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.CommandContext(ctx, "cmd", "/C", command)
	}
	return exec.CommandContext(ctx, "/bin/sh", "-c", command)
}

// sysCombinedOutput 执行命令并返回去除首尾空白后的合并输出。
func sysCombinedOutput(command *exec.Cmd) (string, error) {
	output, err := command.CombinedOutput()
	return strings.TrimSpace(string(output)), err
}

// sysCombinedOutputWithContext 执行带上下文的命令，并将超时错误转换为中文提示。
func sysCombinedOutputWithContext(ctx context.Context, timeout time.Duration, command *exec.Cmd) (string, error) {
	output, err := command.CombinedOutput()
	if err != nil && ctx.Err() == context.DeadlineExceeded {
		return strings.TrimSpace(string(output)), fmt.Errorf("执行命令超时（%s）：%w", timeout, ctx.Err())
	}
	return strings.TrimSpace(string(output)), err
}

// ---------- 路径查找 ----------

// SysSearch 按“当前工作目录 → 可执行文件所在目录 → PATH”的顺序查找命令或文件，
// 返回第一个匹配项的绝对路径；未找到时返回错误。
//
// 示例：
//
//	path, err := utils.SysSearch("go") // 找到时返回绝对路径，如 "/usr/local/go/bin/go"
func SysSearch(name string) (string, error) {
	dirs := make([]string, 0, 4)
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, wd)
	}
	if exe := SysExecPath(); exe != "" {
		dirs = append(dirs, filepath.Dir(exe))
	}
	dirs = append(dirs, filepath.SplitList(SysEnv("PATH"))...)
	return SysSearchInDirs(name, dirs...)
}

// SysSearchInDirs 在指定目录列表中查找命令或文件，返回第一个匹配项的绝对路径。
//
// 名称包含路径分隔符时按路径处理；Windows 下会自动尝试 PATHEXT 中的扩展名。
//
// 示例：
//
//	path, err := utils.SysSearchInDirs("go", "/usr/local/bin", "/usr/bin")
func SysSearchInDirs(name string, dirs ...string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("utils.SysSearchInDirs: 文件名不能为空")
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

// ---------- 信号监听 ----------

// SysOnSignal 监听指定信号，收到信号后异步调用 handler，返回用于停止监听的函数。
//
// 未指定信号时默认监听 os.Interrupt（Ctrl+C）。停止函数可以重复调用。
//
// 示例：
//
//	stop := utils.SysOnSignal(func(sig os.Signal) { fmt.Println("收到信号：", sig) }, os.Interrupt)
//	defer stop()
func SysOnSignal(handler func(signal os.Signal), signals ...os.Signal) (stop func()) {
	if handler == nil {
		return func() {}
	}
	if len(signals) == 0 {
		signals = []os.Signal{os.Interrupt}
	}
	channel := make(chan os.Signal, 1)
	signal.Notify(channel, signals...)
	done := make(chan struct{})
	var once sync.Once
	go func() {
		for {
			select {
			case sig := <-channel:
				handler(sig)
			case <-done:
				return
			}
		}
	}()
	return func() {
		once.Do(func() {
			signal.Stop(channel)
			close(done)
		})
	}
}

// SysOnInterrupt 监听 Ctrl+C（os.Interrupt），返回用于停止监听的函数。
//
// 示例：
//
//	stop := utils.SysOnInterrupt(func() { fmt.Println("正在优雅退出") }); defer stop()
func SysOnInterrupt(handler func()) (stop func()) {
	if handler == nil {
		return func() {}
	}
	return SysOnSignal(func(os.Signal) {
		handler()
	})
}

// ---------- 构建信息 ----------

// SysBuildData 描述当前二进制的构建信息。
type SysBuildData struct {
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

// SysBuildInfo 返回当前二进制的构建信息，基于 runtime/debug.ReadBuildInfo 实现。
//
// 对于未启用模块或以非标准方式构建的程序，Module、Version 等字段可能为空。
//
// 示例：
//
//	info := utils.SysBuildInfo()
//	fmt.Println(info.Version, info.VCSRevision) // 开发构建时 Version 通常为 "(devel)"
func SysBuildInfo() SysBuildData {
	data := SysBuildData{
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
