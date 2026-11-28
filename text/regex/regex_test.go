package regex

import (
	"reflect"
	"strings"
	"testing"
)

// 非法正则表达式，用于统一验证各函数的错误返回。
const invalidPattern = `[`

func TestIsMatch(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		s       string
		want    bool
	}{
		{"数字匹配", `^\d+$`, "12345", true},
		{"非数字", `^\d+$`, "12a45", false},
		{"中文匹配", `^\p{Han}+$`, "你好世界", true},
		{"中文不匹配", `^\p{Han}+$`, "hello 世界", false},
		{"无匹配", `^abc$`, "xyz", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsMatch(tt.pattern, tt.s)
			if err != nil {
				t.Fatalf("IsMatch(%q, %q) 返回错误：%v", tt.pattern, tt.s, err)
			}
			if got != tt.want {
				t.Fatalf("IsMatch(%q, %q) = %v，期望 %v", tt.pattern, tt.s, got, tt.want)
			}
		})
	}

	if _, err := IsMatch(invalidPattern, "123"); err == nil {
		t.Fatal("IsMatch 对非法 pattern 未返回错误")
	} else {
		t.Logf("非法 pattern 错误信息：%v", err)
	}
}

func TestMatch(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		s       string
		want    string
	}{
		{"第一个数字匹配", `\d+`, "订单 2024 年 5 月", "2024"},
		{"第一个中文匹配", `[\p{Han}]+`, "hello 世界 你好", "世界"},
		{"带分组只返回整体", `(\d+)-(\d+)`, "电话 010-1234", "010-1234"},
		{"无匹配", `\d+`, "没有数字", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Match(tt.pattern, tt.s)
			if err != nil {
				t.Fatalf("Match(%q, %q) 返回错误：%v", tt.pattern, tt.s, err)
			}
			if got != tt.want {
				t.Fatalf("Match(%q, %q) = %q，期望 %q", tt.pattern, tt.s, got, tt.want)
			}
		})
	}

	if _, err := Match(invalidPattern, "123"); err == nil {
		t.Fatal("Match 对非法 pattern 未返回错误")
	}
}

func TestMatchAll(t *testing.T) {
	t.Run("所有数字", func(t *testing.T) {
		got, err := MatchAll(`\d+`, "a1b22c333")
		if err != nil {
			t.Fatalf("MatchAll 返回错误：%v", err)
		}
		want := []string{"1", "22", "333"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MatchAll = %v，期望 %v", got, want)
		}
	})

	t.Run("不含子分组", func(t *testing.T) {
		got, err := MatchAll(`(\w+)@(\w+)\.com`, "a@x.com b@y.com")
		if err != nil {
			t.Fatalf("MatchAll 返回错误：%v", err)
		}
		want := []string{"a@x.com", "b@y.com"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MatchAll = %v，期望 %v", got, want)
		}
	})

	t.Run("中文", func(t *testing.T) {
		got, err := MatchAll(`[\p{Han}]+`, "Go 语言 很 好用")
		if err != nil {
			t.Fatalf("MatchAll 返回错误：%v", err)
		}
		want := []string{"语言", "很", "好用"}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MatchAll = %v，期望 %v", got, want)
		}
	})

	t.Run("无匹配", func(t *testing.T) {
		got, err := MatchAll(`\d+`, "abc")
		if err != nil {
			t.Fatalf("MatchAll 返回错误：%v", err)
		}
		if len(got) != 0 {
			t.Fatalf("MatchAll = %v，期望空结果", got)
		}
	})

	if _, err := MatchAll(invalidPattern, "123"); err == nil {
		t.Fatal("MatchAll 对非法 pattern 未返回错误")
	}
}

func TestMatchAllSub(t *testing.T) {
	t.Run("分组", func(t *testing.T) {
		got, err := MatchAllSub(`(\w+)@(\w+)\.com`, "a@x.com b@y.com")
		if err != nil {
			t.Fatalf("MatchAllSub 返回错误：%v", err)
		}
		want := [][]string{
			{"a@x.com", "a", "x"},
			{"b@y.com", "b", "y"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MatchAllSub = %v，期望 %v", got, want)
		}
	})

	t.Run("中文分组", func(t *testing.T) {
		got, err := MatchAllSub(`(\p{Han}+)=(\d+)`, "苹果=3 香蕉=5")
		if err != nil {
			t.Fatalf("MatchAllSub 返回错误：%v", err)
		}
		want := [][]string{
			{"苹果=3", "苹果", "3"},
			{"香蕉=5", "香蕉", "5"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("MatchAllSub = %v，期望 %v", got, want)
		}
	})

	t.Run("无匹配", func(t *testing.T) {
		got, err := MatchAllSub(`(\d+)`, "abc")
		if err != nil {
			t.Fatalf("MatchAllSub 返回错误：%v", err)
		}
		if len(got) != 0 {
			t.Fatalf("MatchAllSub = %v，期望空结果", got)
		}
	})

	if _, err := MatchAllSub(invalidPattern, "123"); err == nil {
		t.Fatal("MatchAllSub 对非法 pattern 未返回错误")
	}
}

func TestReplace(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		s       string
		repl    string
		want    string
	}{
		{"全部替换", `\d+`, "a1b22c333", "#", "a#b#c#"},
		{"分组引用", `(\d+)-(\d+)`, "010-1234 021-5678", "$2-$1", "1234-010 5678-021"},
		{"中文替换", `[\p{Han}]+`, "Go 语言 很好", "中文", "Go 中文 中文"},
		{"无匹配保持原样", `\d+`, "abc", "#", "abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Replace(tt.pattern, tt.s, tt.repl)
			if err != nil {
				t.Fatalf("Replace 返回错误：%v", err)
			}
			if got != tt.want {
				t.Fatalf("Replace = %q，期望 %q", got, tt.want)
			}
		})
	}

	if _, err := Replace(invalidPattern, "123", "#"); err == nil {
		t.Fatal("Replace 对非法 pattern 未返回错误")
	}
}

func TestReplaceFunc(t *testing.T) {
	t.Run("大写转换", func(t *testing.T) {
		got, err := ReplaceFunc(`[a-z]+`, "hello 世界 go", strings.ToUpper)
		if err != nil {
			t.Fatalf("ReplaceFunc 返回错误：%v", err)
		}
		if want := "HELLO 世界 GO"; got != want {
			t.Fatalf("ReplaceFunc = %q，期望 %q", got, want)
		}
	})

	t.Run("数字加一", func(t *testing.T) {
		got, err := ReplaceFunc(`\d+`, "a1b2", func(m string) string {
			if m == "1" {
				return "one"
			}
			return "two"
		})
		if err != nil {
			t.Fatalf("ReplaceFunc 返回错误：%v", err)
		}
		if want := "aonebtwo"; got != want {
			t.Fatalf("ReplaceFunc = %q，期望 %q", got, want)
		}
	})

	t.Run("无匹配保持原样", func(t *testing.T) {
		got, err := ReplaceFunc(`\d+`, "abc", strings.ToUpper)
		if err != nil {
			t.Fatalf("ReplaceFunc 返回错误：%v", err)
		}
		if got != "abc" {
			t.Fatalf("ReplaceFunc = %q，期望 %q", got, "abc")
		}
	})

	if _, err := ReplaceFunc(invalidPattern, "123", strings.ToUpper); err == nil {
		t.Fatal("ReplaceFunc 对非法 pattern 未返回错误")
	}
}

func TestSplit(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		s       string
		want    []string
	}{
		{"逗号分号分割", `[,;]`, "a,b;c", []string{"a", "b", "c"}},
		{"数字分割", `\d+`, "a1b22c", []string{"a", "b", "c"}},
		{"中文分割", `[\p{Han}]+`, "Go语言很好", []string{"Go", ""}},
		{"无匹配返回原串", `\d+`, "abc", []string{"abc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Split(tt.pattern, tt.s)
			if err != nil {
				t.Fatalf("Split 返回错误：%v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Split = %v，期望 %v", got, tt.want)
			}
		})
	}

	if _, err := Split(invalidPattern, "a,b"); err == nil {
		t.Fatal("Split 对非法 pattern 未返回错误")
	}
}

func TestQuote(t *testing.T) {
	raw := `1+1=2 (a.b) [c]`
	quoted := Quote(raw)
	if quoted == raw {
		t.Fatalf("Quote(%q) 未转义元字符", raw)
	}

	ok, err := IsMatch(quoted, raw)
	if err != nil {
		t.Fatalf("Quote 后的 pattern 编译失败：%v", err)
	}
	if !ok {
		t.Fatalf("Quote(%q) = %q，未能按字面量匹配原串", raw, quoted)
	}

	other := `1+1=3 (a.b) [c]`
	if ok, err := IsMatch(quoted, other); err != nil {
		t.Fatalf("IsMatch 返回错误：%v", err)
	} else if ok {
		t.Fatalf("Quote(%q) 匹配了不同字符串 %q", raw, other)
	}

	if got, err := Match(quoted, "前缀 "+raw+" 后缀"); err != nil {
		t.Fatalf("Match 返回错误：%v", err)
	} else if got != raw {
		t.Fatalf("Match(Quote(%q)) = %q，期望 %q", raw, got, raw)
	}
}

func TestValid(t *testing.T) {
	valid := []string{`^\d+$`, `[\p{Han}]+`, `a|b`, Quote(`1+1=2`)}
	for _, pattern := range valid {
		if !Valid(pattern) {
			t.Fatalf("Valid(%q) = false，期望 true", pattern)
		}
	}

	invalid := []string{`[`, `(`, `a{2,1}`, `\`}
	for _, pattern := range invalid {
		if Valid(pattern) {
			t.Fatalf("Valid(%q) = true，期望 false", pattern)
		}
	}
}
