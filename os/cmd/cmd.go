// Package cmd 基于标准库 os.Args 提供命令行参数解析能力，
// 用于读取非选项参数以及 -name=value、-name value 等形式的选项。
//
// 解析规则：以 "-" 或 "--" 开头且后续非空的参数视为选项；选项使用 "="
// 连接时直接取值；单短横线选项（如 -name）未使用 "=" 时，若下一个参数不以
// "-" 开头则将其作为选项值，否则选项值为空字符串；双短横线选项（如 --debug）
// 只通过 "=" 取值，未使用 "=" 时按布尔开关处理，选项值为空字符串。
// 不满足选项格式的参数按出现顺序收集为非选项参数。
package cmd

import (
	"os"
	"strings"
)

// args 保存去除程序名后的命令行参数。测试中可临时替换该变量来注入参数。
var args = os.Args[1:]

// parsed 表示一次解析的结果。
type parsed struct {
	args    []string
	options map[string]string
}

// parse 按包注释中描述的规则解析参数列表，返回非选项参数与选项集合。
func parse(list []string) parsed {
	result := parsed{
		args:    make([]string, 0, len(list)),
		options: make(map[string]string),
	}
	for i := 0; i < len(list); i++ {
		arg := list[i]
		if !isOption(arg) {
			result.args = append(result.args, arg)
			continue
		}
		name, value, hasValue := splitOption(arg)
		if name == "" {
			result.args = append(result.args, arg)
			continue
		}
		if hasValue {
			result.options[name] = value
			continue
		}
		// 双短横线选项按布尔开关处理，不吞掉后续的位置参数。
		if isLongOption(arg) {
			result.options[name] = ""
			continue
		}
		if i+1 < len(list) && !isOption(list[i+1]) {
			result.options[name] = list[i+1]
			i++
			continue
		}
		result.options[name] = ""
	}
	return result
}

// isOption 判断参数是否为形如 -name 或 --name 的选项。
func isOption(arg string) bool {
	if len(arg) < 2 || arg[0] != '-' {
		return false
	}
	return strings.TrimLeft(arg, "-") != ""
}

// isLongOption 判断参数是否为双短横线选项，如 --debug。
func isLongOption(arg string) bool {
	return strings.HasPrefix(arg, "--")
}

// splitOption 将选项参数拆分为名称、值和是否显式带值。
func splitOption(arg string) (name, value string, hasValue bool) {
	name = strings.TrimPrefix(arg, "--")
	if name == arg {
		name = strings.TrimPrefix(arg, "-")
	}
	if index := strings.IndexByte(name, '='); index >= 0 {
		return name[:index], name[index+1:], true
	}
	return name, "", false
}

// Args 返回所有非选项参数，顺序与命令行中出现的顺序一致；没有非选项参数时
// 返回空切片而不是 nil。
//
// 示例：
//
//	list := cmd.Args()
func Args() []string {
	result := parse(args).args
	return result
}

// Arg 返回第 index 个非选项参数。
//
// index 从 0 开始；越界或为负数时返回 def 的第一个元素，未提供 def 时返回 ""。
//
// 示例：
//
//	first := cmd.Arg(0, "default.txt")
func Arg(index int, def ...string) string {
	list := parse(args).args
	if index >= 0 && index < len(list) {
		return list[index]
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// Opt 返回名为 name 的选项值。
//
// 选项存在但未带值时返回空字符串，不会被默认值覆盖；选项不存在时返回
// def 的第一个元素，未提供 def 时返回 ""。
//
// 示例：
//
//	port := cmd.Opt("port", "8080")
func Opt(name string, def ...string) string {
	options := parse(args).options
	if value, ok := options[name]; ok {
		return value
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// OptAll 返回所有已解析的选项，键为选项名、值为选项值。
//
// 返回的是副本，调用方修改不会影响后续解析结果。没有选项时返回空 map。
//
// 示例：
//
//	options := cmd.OptAll()
func OptAll() map[string]string {
	options := parse(args).options
	result := make(map[string]string, len(options))
	for name, value := range options {
		result[name] = value
	}
	return result
}

// HasOpt 判断命令行中是否存在名为 name 的选项。
//
// 示例：
//
//	debug := cmd.HasOpt("debug")
func HasOpt(name string) bool {
	_, ok := parse(args).options[name]
	return ok
}
