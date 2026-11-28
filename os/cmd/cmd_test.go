package cmd

import (
	"reflect"
	"testing"
)

// setArgs 临时替换包级变量 args，并在测试结束后恢复。
func setArgs(t *testing.T, list []string) {
	t.Helper()
	old := args
	args = list
	t.Cleanup(func() {
		args = old
	})
}

func TestArgs(t *testing.T) {
	setArgs(t, []string{"-name=张三", "-port", "8080", "--debug", "file.txt"})

	if got, want := Args(), []string{"file.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Args() = %v, want %v", got, want)
	}
	if got := Arg(0); got != "file.txt" {
		t.Fatalf("Arg(0) = %q, want file.txt", got)
	}
	if got := Arg(1); got != "" {
		t.Fatalf("Arg(1) = %q, want 空字符串", got)
	}
	if got := Arg(1, "default.txt"); got != "default.txt" {
		t.Fatalf("Arg(1, default) = %q, want default.txt", got)
	}
	if got := Arg(-1, "negative"); got != "negative" {
		t.Fatalf("Arg(-1, negative) = %q, want negative", got)
	}
}

func TestOpt(t *testing.T) {
	setArgs(t, []string{"-name=张三", "-port", "8080", "--debug", "file.txt"})

	if got := Opt("name"); got != "张三" {
		t.Fatalf("Opt(name) = %q, want 张三", got)
	}
	if got := Opt("port"); got != "8080" {
		t.Fatalf("Opt(port) = %q, want 8080", got)
	}
	// --debug 存在但未带值，应返回空字符串而不是默认值。
	if got := Opt("debug", "default"); got != "" {
		t.Fatalf("Opt(debug, default) = %q, want 空字符串", got)
	}
	if got := Opt("missing"); got != "" {
		t.Fatalf("Opt(missing) = %q, want 空字符串", got)
	}
	if got := Opt("missing", "fallback"); got != "fallback" {
		t.Fatalf("Opt(missing, fallback) = %q, want fallback", got)
	}
	if !HasOpt("name") {
		t.Fatal("HasOpt(name) = false, want true")
	}
	if !HasOpt("debug") {
		t.Fatal("HasOpt(debug) = false, want true")
	}
	if HasOpt("missing") {
		t.Fatal("HasOpt(missing) = true, want false")
	}
}

func TestOptAll(t *testing.T) {
	setArgs(t, []string{"-name=张三", "-port", "8080", "--debug", "file.txt"})

	want := map[string]string{"name": "张三", "port": "8080", "debug": ""}
	got := OptAll()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("OptAll() = %v, want %v", got, want)
	}

	// 返回副本，修改结果不应影响后续解析。
	got["name"] = "李四"
	if again := OptAll(); again["name"] != "张三" {
		t.Fatalf("OptAll() 应返回副本，再次获取 name = %q, want 张三", again["name"])
	}
}

func TestArgsEmpty(t *testing.T) {
	setArgs(t, []string{})

	if got := Args(); len(got) != 0 {
		t.Fatalf("Args() = %v, want 空切片", got)
	}
	if got := Arg(0); got != "" {
		t.Fatalf("Arg(0) = %q, want 空字符串", got)
	}
	if got := Arg(0, "default"); got != "default" {
		t.Fatalf("Arg(0, default) = %q, want default", got)
	}
	if got := Opt("name"); got != "" {
		t.Fatalf("Opt(name) = %q, want 空字符串", got)
	}
	if got := Opt("name", "default"); got != "default" {
		t.Fatalf("Opt(name, default) = %q, want default", got)
	}
	if HasOpt("name") {
		t.Fatal("HasOpt(name) = true, want false")
	}
	if got := OptAll(); len(got) != 0 {
		t.Fatalf("OptAll() = %v, want 空 map", got)
	}
}

func TestOptionForms(t *testing.T) {
	setArgs(t, []string{"-a=1", "--b=2", "-c", "3", "--d", "-e=", "--", "-"})

	wantOptions := map[string]string{
		"a": "1",
		"b": "2",
		"c": "3",
		"d": "",
		"e": "",
	}
	if got := OptAll(); !reflect.DeepEqual(got, wantOptions) {
		t.Fatalf("OptAll() = %v, want %v", got, wantOptions)
	}
	if got, want := Args(), []string{"--", "-"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Args() = %v, want %v", got, want)
	}
}

func TestLongOptionWithoutValue(t *testing.T) {
	// 双短横线选项未使用 "=" 时按布尔开关处理，不吞掉后面的位置参数。
	setArgs(t, []string{"--debug", "file.txt"})

	if got := Opt("debug"); got != "" {
		t.Fatalf("Opt(debug) = %q, want 空字符串", got)
	}
	if !HasOpt("debug") {
		t.Fatal("HasOpt(debug) = false, want true")
	}
	if got, want := Args(), []string{"file.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Args() = %v, want %v", got, want)
	}
}

func TestOptionValueNotSwallowed(t *testing.T) {
	setArgs(t, []string{"-a", "-b", "x"})

	if got := Opt("a"); got != "" {
		t.Fatalf("Opt(a) = %q, want 空字符串", got)
	}
	if !HasOpt("a") {
		t.Fatal("HasOpt(a) = false, want true")
	}
	if got := Opt("b"); got != "x" {
		t.Fatalf("Opt(b) = %q, want x", got)
	}
	if got := Args(); len(got) != 0 {
		t.Fatalf("Args() = %v, want 空切片", got)
	}
}

func TestArgsOrder(t *testing.T) {
	setArgs(t, []string{"run", "-n", "2", "a.txt", "b.txt"})

	if got, want := Args(), []string{"run", "a.txt", "b.txt"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Args() = %v, want %v", got, want)
	}
	if got := Opt("n"); got != "2" {
		t.Fatalf("Opt(n) = %q, want 2", got)
	}
	if got := Arg(2); got != "b.txt" {
		t.Fatalf("Arg(2) = %q, want b.txt", got)
	}
}
