// Package proc 提供进程信息、命令执行与信号监听工具。
package proc

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"os/user"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Hostname 返回当前主机名，获取失败时返回空字符串。
//
// 示例：
//
//	hostname := proc.Hostname() // 例如 "my-laptop"
func Hostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	return hostname
}

// Username 返回当前登录用户名。
//
// 优先使用 os/user 的结果；获取失败时依次回退到 USER、USERNAME 环境变量。
//
// 示例：
//
//	username := proc.Username() // 例如 "root" 或 "Administrator"
func Username() string {
	if current, err := user.Current(); err == nil && current.Username != "" {
		return current.Username
	}
	if value := os.Getenv("USER"); value != "" {
		return value
	}
	return os.Getenv("USERNAME")
}

// HomeDir 返回当前用户的主目录，获取失败时返回空字符串。
//
// 示例：
//
//	home := proc.HomeDir() // 例如 "/home/user" 或 "C:\Users\user"
func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// TempDir 返回当前系统的临时目录路径。
//
// 示例：
//
//	temp := proc.TempDir() // 例如 "/tmp"
func TempDir() string {
	return os.TempDir()
}

// NumCPU 返回当前机器的逻辑 CPU 数量。
//
// 示例：
//
//	workers := proc.NumCPU() // 例如 8
func NumCPU() int {
	return runtime.NumCPU()
}

// OS 返回当前运行的操作系统，例如 windows、linux、darwin。
//
// 示例：
//
//	osName := proc.OS() // 例如 "windows"
func OS() string {
	return runtime.GOOS
}

// Arch 返回当前运行的 CPU 架构，例如 amd64、arm64。
//
// 示例：
//
//	arch := proc.Arch() // 例如 "amd64"
func Arch() string {
	return runtime.GOARCH
}

// IsWindows 判断程序是否运行在 Windows 上。
//
// 示例：
//
//	isWindows := proc.IsWindows()
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// IsLinux 判断程序是否运行在 Linux 上。
//
// 示例：
//
//	isLinux := proc.IsLinux()
func IsLinux() bool {
	return runtime.GOOS == "linux"
}

// IsMac 判断程序是否运行在 macOS（darwin）上。
//
// 示例：
//
//	isMac := proc.IsMac()
func IsMac() bool {
	return runtime.GOOS == "darwin"
}

// IsAmd64 判断程序是否运行在 amd64（x86-64）架构上。
//
// 示例：
//
//	isAmd64 := proc.IsAmd64()
func IsAmd64() bool {
	return runtime.GOARCH == "amd64"
}

// IsArm64 判断程序是否运行在 arm64 架构上。
//
// 示例：
//
//	isArm64 := proc.IsArm64()
func IsArm64() bool {
	return runtime.GOARCH == "arm64"
}

// Pid 返回当前进程的进程 ID。
//
// 示例：
//
//	pid := proc.Pid() // 例如 12345
func Pid() int {
	return os.Getpid()
}

// PPid 返回当前进程的父进程 ID。
//
// 示例：
//
//	ppid := proc.PPid()
func PPid() int {
	return os.Getppid()
}

// ExecPath 返回当前可执行文件的绝对路径，获取失败时返回空字符串。
//
// 示例：
//
//	exe := proc.ExecPath() // 例如 "/app/server"
func ExecPath() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

// Args 返回当前进程的命令行参数（不含程序名，即 os.Args[1:]）。
//
// 示例：
//
//	args := proc.Args() // 例如启动命令为 ./app -env=prod 时得到 ["-env=prod"]
func Args() []string {
	return os.Args[1:]
}

// ---------- 命令执行 ----------

// Shell 通过系统默认 Shell 执行命令，返回合并后的标准输出与标准错误。
//
// Windows 使用 cmd /C，其他系统使用 /bin/sh -c。
// 注意：命令会经过 Shell 解析，命令内容来自外部输入时需自行防范注入风险。
//
// 示例：
//
//	out, err := proc.Shell("go version") // out 为合并后的输出，已去除首尾空白
func Shell(command string) (string, error) {
	return sysCombinedOutput(sysShellCommand(command))
}

// ShellRun 通过系统默认 Shell 执行命令，忽略输出，仅返回错误。
//
// 示例：
//
//	err := proc.ShellRun("go mod tidy") // 只关心命令是否执行成功
func ShellRun(command string) error {
	_, err := Shell(command)
	return err
}

// ShellWithTimeout 在指定超时时间内通过系统默认 Shell 执行命令。
//
// 超时后进程会被强制结束，返回的错误中带有“执行命令超时”提示。
//
// 示例：
//
//	out, err := proc.ShellWithTimeout(5*time.Second, "go version")
func ShellWithTimeout(timeout time.Duration, command string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return sysCombinedOutputWithContext(ctx, timeout, sysShellCommandContext(ctx, command))
}

// Run 直接执行指定程序（不经过 Shell），返回合并后的输出。
//
// 示例：
//
//	out, err := proc.Run("go", "version") // 参数不会经过 Shell 解析
func Run(name string, args ...string) (string, error) {
	return sysCombinedOutput(exec.Command(name, args...))
}

// RunInDir 在指定工作目录下直接执行程序，返回合并后的输出。
//
// 示例：
//
//	out, err := proc.RunInDir("/path/to/repo", "git", "status", "--short")
func RunInDir(dir, name string, args ...string) (string, error) {
	command := exec.Command(name, args...)
	command.Dir = dir
	return sysCombinedOutput(command)
}

// RunWithTimeout 在指定超时时间内直接执行程序，返回合并后的输出。
//
// 超时后进程会被强制结束，返回的错误中带有“执行命令超时”提示。
//
// 示例：
//
//	out, err := proc.RunWithTimeout(3*time.Second, "go", "version")
func RunWithTimeout(timeout time.Duration, name string, args ...string) (string, error) {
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

// OnSignal 监听指定信号，收到信号后异步调用 handler，返回用于停止监听的函数。
//
// 未指定信号时默认监听 os.Interrupt（Ctrl+C）。停止函数可以重复调用。
//
// 示例：
//
//	stop := proc.OnSignal(func(sig os.Signal) { fmt.Println("收到信号：", sig) }, os.Interrupt)
//	defer stop()
func OnSignal(handler func(signal os.Signal), signals ...os.Signal) (stop func()) {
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

// OnInterrupt 监听 Ctrl+C（os.Interrupt），返回用于停止监听的函数。
//
// 示例：
//
//	stop := proc.OnInterrupt(func() { fmt.Println("正在优雅退出") }); defer stop()
func OnInterrupt(handler func()) (stop func()) {
	if handler == nil {
		return func() {}
	}
	return OnSignal(func(os.Signal) {
		handler()
	})
}
