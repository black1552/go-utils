package proc

import (
	"os"
	"runtime"
	"testing"
	"time"
)

func TestSysInfo(t *testing.T) {
	if got := OS(); got != runtime.GOOS {
		t.Errorf("OS = %q，期望 %q", got, runtime.GOOS)
	}
	if got := Arch(); got != runtime.GOARCH {
		t.Errorf("Arch = %q，期望 %q", got, runtime.GOARCH)
	}
	if got := NumCPU(); got <= 0 {
		t.Errorf("NumCPU = %d，期望大于 0", got)
	}
	if got := Pid(); got != os.Getpid() {
		t.Errorf("Pid = %d，期望 %d", got, os.Getpid())
	}
	if got := PPid(); got != os.Getppid() {
		t.Errorf("PPid = %d，期望 %d", got, os.Getppid())
	}
	if got := IsWindows(); got != (runtime.GOOS == "windows") {
		t.Errorf("IsWindows = %v", got)
	}
	if got := IsLinux(); got != (runtime.GOOS == "linux") {
		t.Errorf("IsLinux = %v", got)
	}
	if got := IsMac(); got != (runtime.GOOS == "darwin") {
		t.Errorf("IsMac = %v", got)
	}
	if got := IsAmd64(); got != (runtime.GOARCH == "amd64") {
		t.Errorf("IsAmd64 = %v", got)
	}
	if got := IsArm64(); got != (runtime.GOARCH == "arm64") {
		t.Errorf("IsArm64 = %v", got)
	}
	if got := TempDir(); got != os.TempDir() {
		t.Errorf("TempDir = %q，期望 %q", got, os.TempDir())
	}
	if got := ExecPath(); got == "" {
		t.Error("ExecPath 不应为空")
	}

	if got := Args(); len(got) != len(os.Args)-1 {
		t.Errorf("Args 长度 = %d，期望 %d", len(got), len(os.Args)-1)
	}
	// 主机名、用户名、主目录在不同环境下可能为空，这里只验证不 panic。
	t.Logf("hostname=%q username=%q home=%q", Hostname(), Username(), HomeDir())
}

func TestSysShell(t *testing.T) {
	output, err := Shell("echo hello")
	if err != nil {
		t.Fatalf("Shell 失败: %v，输出: %s", err, output)
	}
	if output != "hello" {
		t.Errorf("Shell 输出 = %q，期望 %q", output, "hello")
	}

	if err := ShellRun("echo hello"); err != nil {
		t.Errorf("ShellRun 失败: %v", err)
	}

	if _, err := Shell("exit 1"); err == nil {
		t.Error("Shell 执行失败命令应返回错误")
	}
}

func TestSysShellWithTimeout(t *testing.T) {
	if _, err := ShellWithTimeout(0, "echo hello"); err == nil {
		t.Error("超时时间为 0 时应返回错误")
	}
}

func TestSysRun(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("无法获取可执行文件路径: %v", err)
	}

	if _, err := Run(exe, "-test.run=^$"); err != nil {
		t.Fatalf("Run 失败: %v", err)
	}
	if _, err := RunInDir(t.TempDir(), exe, "-test.run=^$"); err != nil {
		t.Fatalf("RunInDir 失败: %v", err)
	}
	if _, err := RunWithTimeout(time.Minute, exe, "-test.run=^$"); err != nil {
		t.Fatalf("RunWithTimeout 失败: %v", err)
	}
	if _, err := Run("go-utils-test-not-exist"); err == nil {
		t.Error("Run 执行不存在的命令应返回错误")
	}
}

func TestSysSignal(t *testing.T) {
	stop := OnInterrupt(func() {})
	stop()
	stop() // 重复调用应为幂等

	stop = OnSignal(nil)
	if stop == nil {
		t.Error("OnSignal(nil) 应返回非 nil 的停止函数")
	}
	stop()
}
