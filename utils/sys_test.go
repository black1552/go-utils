package utils

import (
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSysEnv(t *testing.T) {
	const key = "GO_UTILS_TEST_SYS_ENV"
	const value = "测试值"

	if err := SysSetEnv(key, value); err != nil {
		t.Fatalf("SysSetEnv 失败: %v", err)
	}
	t.Cleanup(func() {
		_ = SysUnsetEnv(key)
	})

	if got := SysEnv(key); got != value {
		t.Errorf("SysEnv = %q，期望 %q", got, value)
	}
	if got := SysEnv(key + "_missing"); got != "" {
		t.Errorf("SysEnv 缺失且无默认值 = %q，期望空字符串", got)
	}
	if got := SysEnv(key+"_missing", "默认值"); got != "默认值" {
		t.Errorf("SysEnv 缺失时默认值 = %q，期望 %q", got, "默认值")
	}
	if !SysEnvContains(key) {
		t.Error("SysEnvContains 应返回 true")
	}
	if SysEnvContains(key + "_missing") {
		t.Error("SysEnvContains 对不存在的变量应返回 false")
	}
	if m := SysEnvMap(); m[key] != value {
		t.Errorf("SysEnvMap 中未找到测试变量: %v", m[key])
	}
	if all := SysEnvAll(); !strings.Contains(strings.Join(all, "\n"), key+"="+value) {
		t.Errorf("SysEnvAll 中未找到测试变量")
	}
	if filtered := SysEnvFilter("GO_UTILS_TEST_SYS_"); filtered[key] != value {
		t.Errorf("SysEnvFilter 结果不正确: %v", filtered)
	}
	if filtered := SysEnvFilter(""); len(filtered) == 0 {
		t.Error("SysEnvFilter 空前缀应返回全部环境变量")
	}

	if err := SysUnsetEnv(key); err != nil {
		t.Fatalf("SysUnsetEnv 失败: %v", err)
	}
	if SysEnvContains(key) {
		t.Error("SysUnsetEnv 后变量仍存在")
	}
	if err := SysUnsetEnv(key + "_not_exists"); err != nil {
		t.Errorf("SysUnsetEnv 不存在的变量不应报错: %v", err)
	}
}

func TestSysInfo(t *testing.T) {
	if got := SysOS(); got != runtime.GOOS {
		t.Errorf("SysOS = %q，期望 %q", got, runtime.GOOS)
	}
	if got := SysArch(); got != runtime.GOARCH {
		t.Errorf("SysArch = %q，期望 %q", got, runtime.GOARCH)
	}
	if got := SysNumCPU(); got <= 0 {
		t.Errorf("SysNumCPU = %d，期望大于 0", got)
	}
	if got := SysPid(); got != os.Getpid() {
		t.Errorf("SysPid = %d，期望 %d", got, os.Getpid())
	}
	if got := SysPPid(); got != os.Getppid() {
		t.Errorf("SysPPid = %d，期望 %d", got, os.Getppid())
	}
	if got := SysIsWindows(); got != (runtime.GOOS == "windows") {
		t.Errorf("SysIsWindows = %v", got)
	}
	if got := SysIsLinux(); got != (runtime.GOOS == "linux") {
		t.Errorf("SysIsLinux = %v", got)
	}
	if got := SysIsMac(); got != (runtime.GOOS == "darwin") {
		t.Errorf("SysIsMac = %v", got)
	}
	if got := SysIsAmd64(); got != (runtime.GOARCH == "amd64") {
		t.Errorf("SysIsAmd64 = %v", got)
	}
	if got := SysIsArm64(); got != (runtime.GOARCH == "arm64") {
		t.Errorf("SysIsArm64 = %v", got)
	}
	if got := SysTempDir(); got != os.TempDir() {
		t.Errorf("SysTempDir = %q，期望 %q", got, os.TempDir())
	}
	if got := SysExecPath(); got == "" {
		t.Error("SysExecPath 不应为空")
	}
	if got := SelfPath(); got == "" {
		t.Error("SelfPath 不应为空（应已由 init 初始化）")
	}
	if got := SysArgs(); len(got) != len(os.Args)-1 {
		t.Errorf("SysArgs 长度 = %d，期望 %d", len(got), len(os.Args)-1)
	}
	// 主机名、用户名、主目录在不同环境下可能为空，这里只验证不 panic。
	t.Logf("hostname=%q username=%q home=%q", SysHostname(), SysUsername(), SysHomeDir())
}

func TestSysShell(t *testing.T) {
	output, err := SysShell("echo hello")
	if err != nil {
		t.Fatalf("SysShell 失败: %v，输出: %s", err, output)
	}
	if output != "hello" {
		t.Errorf("SysShell 输出 = %q，期望 %q", output, "hello")
	}

	if err := SysShellRun("echo hello"); err != nil {
		t.Errorf("SysShellRun 失败: %v", err)
	}

	if _, err := SysShell("exit 1"); err == nil {
		t.Error("SysShell 执行失败命令应返回错误")
	}
}

func TestSysShellWithTimeout(t *testing.T) {
	if _, err := SysShellWithTimeout(0, "echo hello"); err == nil {
		t.Error("超时时间为 0 时应返回错误")
	}
}

func TestSysRun(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("无法获取可执行文件路径: %v", err)
	}

	if _, err := SysRun(exe, "-test.run=^$"); err != nil {
		t.Fatalf("SysRun 失败: %v", err)
	}
	if _, err := SysRunInDir(t.TempDir(), exe, "-test.run=^$"); err != nil {
		t.Fatalf("SysRunInDir 失败: %v", err)
	}
	if _, err := SysRunWithTimeout(time.Minute, exe, "-test.run=^$"); err != nil {
		t.Fatalf("SysRunWithTimeout 失败: %v", err)
	}
	if _, err := SysRun("go-utils-test-not-exist"); err == nil {
		t.Error("SysRun 执行不存在的命令应返回错误")
	}
}

func TestSysSearch(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Skipf("无法获取可执行文件路径: %v", err)
	}

	got, err := SysSearch(exe)
	if err != nil {
		t.Fatalf("SysSearch 绝对路径失败: %v", err)
	}
	if got == "" {
		t.Error("SysSearch 返回空路径")
	}

	if _, err := SysSearch("go-utils-test-not-exist"); err == nil {
		t.Error("SysSearch 查找不存在的命令应返回错误")
	}
	if _, err := SysSearch(""); err == nil {
		t.Error("SysSearch 空名称应返回错误")
	}

	if _, err := SysSearchInDirs(exe, t.TempDir()); err != nil {
		t.Errorf("SysSearchInDirs 查找绝对路径失败: %v", err)
	}
}

func TestSysSignal(t *testing.T) {
	stop := SysOnInterrupt(func() {})
	stop()
	stop() // 重复调用应为幂等

	stop = SysOnSignal(nil)
	if stop == nil {
		t.Error("SysOnSignal(nil) 应返回非 nil 的停止函数")
	}
	stop()
}

func TestSysBuildInfo(t *testing.T) {
	info := SysBuildInfo()
	if !strings.HasPrefix(info.GoVersion, "go") {
		t.Errorf("SysBuildInfo.GoVersion = %q，期望以 go 开头", info.GoVersion)
	}
	if info.Settings == nil {
		t.Error("SysBuildInfo.Settings 不应为 nil")
	}
	t.Logf("module=%q version=%q go=%q vcs=%q", info.Module, info.Version, info.GoVersion, info.VCSRevision)
}
