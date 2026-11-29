// Package env 提供环境变量读写工具。
package env

import (
	"os"
	"strings"
)

// Get 获取指定环境变量的值。
//
// 环境变量不存在时返回可选参数 def 的第一个值；未提供 def 时返回空字符串。
// 若变量存在但值为空，同样返回空字符串（与 os.LookupEnv 的行为区分开）。
//
// 示例：
//
//	mode := env.Get("GIN_MODE", "debug") // 未设置时返回 "debug"
func Get(key string, def ...string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// Set 设置环境变量。
//
// 示例：
//
//	err := env.Set("APP_ENV", "prod")
func Set(key, value string) error {
	return os.Setenv(key, value)
}

// Remove 取消一个或多个环境变量，遇到第一个错误时立即返回。
//
// 示例：
//
//	err := env.Remove("APP_ENV", "APP_DEBUG")
func Remove(keys ...string) error {
	for _, key := range keys {
		if err := os.Unsetenv(key); err != nil {
			return err
		}
	}
	return nil
}

// Contains 判断指定环境变量是否存在（值可以为空）。
//
// 示例：
//
//	ok := env.Contains("GIN_MODE") // 变量存在但值为空时同样为 true
func Contains(key string) bool {
	_, ok := os.LookupEnv(key)
	return ok
}

// All 返回当前进程的全部环境变量，元素格式为 "KEY=VALUE"。
//
// 示例：
//
//	envs := env.All() // 每个元素形如 "PATH=/usr/local/bin"
func All() []string {
	return os.Environ()
}

// Map 返回当前进程的全部环境变量（键值对形式）。
//
// 注意：Windows 下环境变量名不区分大小写，这里保留原始大小写。
//
// 示例：
//
//	env := env.Map()
//	path := env["PATH"]
func Map() map[string]string {
	pairs := os.Environ()
	result := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		key, value, _ := strings.Cut(pair, "=")
		result[key] = value
	}
	return result
}

// Filter 返回名称以 prefix 开头的环境变量键值对；prefix 为空时返回全部。
//
// 示例：
//
//	appEnv := env.Filter("APP_") // 仅返回 APP_ 开头的变量
func Filter(prefix string) map[string]string {
	all := Map()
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
