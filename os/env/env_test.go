package env

import (
	"strings"
	"testing"
)

func TestSysEnv(t *testing.T) {
	const key = "GO_UTILS_TEST_SYS_ENV"
	const value = "测试值"

	if err := Set(key, value); err != nil {
		t.Fatalf("Set 失败: %v", err)
	}
	t.Cleanup(func() {
		_ = Remove(key)
	})

	if got := Get(key); got != value {
		t.Errorf("Get = %q，期望 %q", got, value)
	}
	if got := Get(key + "_missing"); got != "" {
		t.Errorf("Get 缺失且无默认值 = %q，期望空字符串", got)
	}
	if got := Get(key+"_missing", "默认值"); got != "默认值" {
		t.Errorf("Get 缺失时默认值 = %q，期望 %q", got, "默认值")
	}
	if !Contains(key) {
		t.Error("Contains 应返回 true")
	}
	if Contains(key + "_missing") {
		t.Error("Contains 对不存在的变量应返回 false")
	}
	if m := Map(); m[key] != value {
		t.Errorf("Map 中未找到测试变量: %v", m[key])
	}
	if all := All(); !strings.Contains(strings.Join(all, "\n"), key+"="+value) {
		t.Errorf("All 中未找到测试变量")
	}
	if filtered := Filter("GO_UTILS_TEST_SYS_"); filtered[key] != value {
		t.Errorf("Filter 结果不正确: %v", filtered)
	}
	if filtered := Filter(""); len(filtered) == 0 {
		t.Error("Filter 空前缀应返回全部环境变量")
	}

	if err := Remove(key); err != nil {
		t.Fatalf("Remove 失败: %v", err)
	}
	if Contains(key) {
		t.Error("Remove 后变量仍存在")
	}
	if err := Remove(key + "_not_exists"); err != nil {
		t.Errorf("Remove 不存在的变量不应报错: %v", err)
	}
}
