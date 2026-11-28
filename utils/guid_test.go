package utils

import (
	"regexp"
	"strings"
	"testing"
)

var guidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestGuid(t *testing.T) {
	id := Guid()
	if len(id) != 36 {
		t.Fatalf("Guid() 长度 = %d，期望 36，值: %q", len(id), id)
	}

	parts := strings.Split(id, "-")
	if len(parts) != 5 {
		t.Fatalf("Guid() 分段数 = %d，期望 5，值: %q", len(parts), id)
	}
	for i, want := range []int{8, 4, 4, 4, 12} {
		if len(parts[i]) != want {
			t.Errorf("Guid() 第 %d 段长度 = %d，期望 %d，值: %q", i+1, len(parts[i]), want, id)
		}
	}

	if !guidPattern.MatchString(id) {
		t.Errorf("Guid() 不符合 8-4-4-4-12 格式或版本/变体位不合法: %q", id)
	}
	// 第 13 个十六进制字符（索引 14）为版本号 4。
	if id[14] != '4' {
		t.Errorf("Guid() 版本位 = %q，期望 '4'，值: %q", id[14], id)
	}
	// 第 17 个十六进制字符（索引 19）为变体位，取值为 8、9、a、b。
	if !strings.ContainsRune("89ab", rune(id[19])) {
		t.Errorf("Guid() 变体位 = %q，期望 8/9/a/b，值: %q", id[19], id)
	}
	// 必须为小写。
	if id != strings.ToLower(id) {
		t.Errorf("Guid() 应返回小写字符串: %q", id)
	}
}

func TestGuidShort(t *testing.T) {
	id := GuidShort()
	if len(id) != 32 {
		t.Fatalf("GuidShort() 长度 = %d，期望 32，值: %q", len(id), id)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(id) {
		t.Errorf("GuidShort() 不是 32 位小写十六进制字符串: %q", id)
	}
	if strings.Contains(id, "-") {
		t.Errorf("GuidShort() 不应包含连字符: %q", id)
	}
}

func TestGuidUnique(t *testing.T) {
	const count = 100
	seen := make(map[string]struct{}, count)
	for i := 0; i < count; i++ {
		id := Guid()
		if _, ok := seen[id]; ok {
			t.Fatalf("连续生成 %d 个 Guid() 出现重复: %q", count, id)
		}
		seen[id] = struct{}{}
	}
}
