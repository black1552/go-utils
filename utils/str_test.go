package utils

import (
	"reflect"
	"testing"
)

func TestStrContains(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		substr string
		want   bool
	}{
		{"包含子串", "hello", "ell", true},
		{"不包含子串", "hello", "xyz", false},
		{"中文子串", "你好世界", "世界", true},
		{"空子串", "abc", "", true},
		{"源串与子串均为空", "", "", true},
		{"空源串", "", "a", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrContains(tt.s, tt.substr); got != tt.want {
				t.Errorf("StrContains(%q, %q) = %v，期望 %v", tt.s, tt.substr, got, tt.want)
			}
		})
	}
}

func TestStrContainsAny(t *testing.T) {
	tests := []struct {
		name  string
		s     string
		chars string
		want  bool
	}{
		{"命中任一字符", "hello", "lo", true},
		{"未命中任何字符", "hello", "xyz", false},
		{"中文命中", "你好", "好", true},
		{"字符集为空", "abc", "", false},
		{"均空", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrContainsAny(tt.s, tt.chars); got != tt.want {
				t.Errorf("StrContainsAny(%q, %q) = %v，期望 %v", tt.s, tt.chars, got, tt.want)
			}
		})
	}
}

func TestStrContainsI(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		substr string
		want   bool
	}{
		{"大小写不同", "Hello", "hello", true},
		{"子串全大写", "Hello", "ELL", true},
		{"不匹配", "hello", "xyz", false},
		{"中文子串", "你好世界", "世界", true},
		{"空子串", "abc", "", true},
		{"非 ASCII 大小写", "Ärger", "ärger", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrContainsI(tt.s, tt.substr); got != tt.want {
				t.Errorf("StrContainsI(%q, %q) = %v，期望 %v", tt.s, tt.substr, got, tt.want)
			}
		})
	}
}

func TestStrHasPrefix(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		prefix string
		want   bool
	}{
		{"普通前缀", "hello", "he", true},
		{"不是前缀", "hello", "lo", false},
		{"中文前缀", "你好世界", "你好", true},
		{"空前缀", "abc", "", true},
		{"空串与空前缀", "", "", true},
		{"前缀比源串长", "hi", "hello", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrHasPrefix(tt.s, tt.prefix); got != tt.want {
				t.Errorf("StrHasPrefix(%q, %q) = %v，期望 %v", tt.s, tt.prefix, got, tt.want)
			}
		})
	}
}

func TestStrHasSuffix(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		suffix string
		want   bool
	}{
		{"普通后缀", "hello", "lo", true},
		{"不是后缀", "hello", "he", false},
		{"中文后缀", "你好世界", "世界", true},
		{"空后缀", "abc", "", true},
		{"空串与空后缀", "", "", true},
		{"后缀比源串长", "hi", "hello", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrHasSuffix(tt.s, tt.suffix); got != tt.want {
				t.Errorf("StrHasSuffix(%q, %q) = %v，期望 %v", tt.s, tt.suffix, got, tt.want)
			}
		})
	}
}

func TestStrCount(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		substr string
		want   int
	}{
		{"普通计数", "cheese", "e", 3},
		{"中文计数", "你好你好", "你好", 2},
		{"空子串返回零", "abc", "", 0},
		{"空源串", "", "a", 0},
		{"未出现", "abc", "z", 0},
		{"非重叠计数", "aaaa", "aa", 2},
		{"单字符", "a", "a", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrCount(tt.s, tt.substr); got != tt.want {
				t.Errorf("StrCount(%q, %q) = %d，期望 %d", tt.s, tt.substr, got, tt.want)
			}
		})
	}
}

func TestStrSplit(t *testing.T) {
	tests := []struct {
		name string
		s    string
		sep  string
		want []string
	}{
		{"普通分隔", "a,b,c", ",", []string{"a", "b", "c"}},
		{"中文元素", "你好,世界", ",", []string{"你好", "世界"}},
		{"sep 为空按 rune 拆分", "a你b", "", []string{"a", "你", "b"}},
		{"空串返回空切片", "", ",", []string{}},
		{"空串且 sep 为空", "", "", []string{}},
		{"分隔符不存在", "abc", ",", []string{"abc"}},
		{"连续分隔产生空项", "a,,b", ",", []string{"a", "", "b"}},
		{"多字符分隔符", "a::b::c", "::", []string{"a", "b", "c"}},
		{"单字符", "a", ",", []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrSplit(tt.s, tt.sep); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StrSplit(%q, %q) = %v，期望 %v", tt.s, tt.sep, got, tt.want)
			}
		})
	}
}

func TestStrSplitAndTrim(t *testing.T) {
	tests := []struct {
		name string
		s    string
		sep  string
		want []string
	}{
		{"去除首尾空白", " a , b ", ",", []string{"a", "b"}},
		{"中文与空白", " 你好 , 世界 ", ",", []string{"你好", "世界"}},
		{"丢弃空项", "a,,b", ",", []string{"a", "b"}},
		{"全为空白项", " , , ", ",", []string{}},
		{"空串", "", ",", []string{}},
		{"sep 为空按 rune 拆分并去空白", " a 中 ", "", []string{"a", "中"}},
		{"制表符", "\ta\t,\tb\t", ",", []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrSplitAndTrim(tt.s, tt.sep); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StrSplitAndTrim(%q, %q) = %v，期望 %v", tt.s, tt.sep, got, tt.want)
			}
		})
	}
}

func TestStrSplitLines(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want []string
	}{
		{"多行", "a\nb\nc", []string{"a", "b", "c"}},
		{"CRLF 去掉行尾回车", "a\r\nb\r\n", []string{"a", "b"}},
		{"中文行", "你好\n世界", []string{"你好", "世界"}},
		{"保留中间空行", "a\n\nb", []string{"a", "", "b"}},
		{"忽略末尾空行", "a\n\n\n", []string{"a"}},
		{"空串", "", []string{}},
		{"仅换行符", "\n\n", []string{}},
		{"行尾单独回车", "a\r", []string{"a"}},
		{"单行无换行", "hello", []string{"hello"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrSplitLines(tt.s); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("StrSplitLines(%q) = %v，期望 %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrJoin(t *testing.T) {
	tests := []struct {
		name  string
		items []string
		sep   string
		want  string
	}{
		{"普通连接", []string{"a", "b", "c"}, "-", "a-b-c"},
		{"中文连接", []string{"你", "好"}, "", "你好"},
		{"空切片", []string{}, ",", ""},
		{"nil 切片", nil, ",", ""},
		{"单元素", []string{"a"}, ",", "a"},
		{"含空项", []string{"a", "", "b"}, ",", "a,,b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrJoin(tt.items, tt.sep); got != tt.want {
				t.Errorf("StrJoin(%v, %q) = %q，期望 %q", tt.items, tt.sep, got, tt.want)
			}
		})
	}
}

func TestStrReplace(t *testing.T) {
	tests := []struct {
		name string
		s    string
		old  string
		new  string
		want string
	}{
		{"全部替换", "a-b-a", "a", "x", "x-b-x"},
		{"中文替换", "你好世界你好", "你好", "hi", "hi世界hi"},
		{"未匹配", "abc", "z", "x", "abc"},
		{"old 为空按 rune 边界插入", "abc", "", "x", "xaxbxcx"},
		{"源串为空", "", "a", "b", ""},
		{"new 为空删除", "a-b-a", "a", "", "-b-"},
		{"特殊字符按字面替换", "a.b a.b", "a.b", "x", "x x"},
		{"替换内容含美元符号", "abc", "b", "$1", "a$1c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrReplace(tt.s, tt.old, tt.new); got != tt.want {
				t.Errorf("StrReplace(%q, %q, %q) = %q，期望 %q", tt.s, tt.old, tt.new, got, tt.want)
			}
		})
	}
}

func TestStrReplaceI(t *testing.T) {
	tests := []struct {
		name string
		s    string
		old  string
		new  string
		want string
	}{
		{"忽略大小写全部替换", "Hello HELLO hello", "hello", "hi", "hi hi hi"},
		{"正则元字符按字面替换", "a.b A.B", "a.b", "x", "x x"},
		{"替换内容含美元符号", "Hello", "hello", "$1", "$1"},
		{"中文替换", "你好世界", "世界", "Go", "你好Go"},
		{"未匹配", "abc", "z", "x", "abc"},
		{"old 为空原样返回", "abc", "", "x", "abc"},
		{"大小写混合", "GoLang goLANG gOlang", "golang", "go", "go go go"},
		{"特殊括号", "a(a(", "a(", "x", "xx"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrReplaceI(tt.s, tt.old, tt.new); got != tt.want {
				t.Errorf("StrReplaceI(%q, %q, %q) = %q，期望 %q", tt.s, tt.old, tt.new, got, tt.want)
			}
		})
	}
}

func TestStrTrim(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"首尾空白", "  hello  ", "hello"},
		{"混合空白与中文", "\t\n 中文 \r\n", "中文"},
		{"无空白", "abc", "abc"},
		{"空串", "", ""},
		{"全空白", "   ", ""},
		{"中间空格保留", "你 好", "你 好"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrTrim(tt.s); got != tt.want {
				t.Errorf("StrTrim(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrTrimLeft(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		cutset string
		want   string
	}{
		{"去除左侧字符", "xxhello", "x", "hello"},
		{"去除左侧空格", "  a ", " ", "a "},
		{"中文 cutset", "前缀中文", "前缀", "中文"},
		{"未匹配", "abc", "x", "abc"},
		{"cutset 为空", "abc", "", "abc"},
		{"空串", "", "x", ""},
		{"全部被裁剪", "xxx", "x", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrTrimLeft(tt.s, tt.cutset); got != tt.want {
				t.Errorf("StrTrimLeft(%q, %q) = %q，期望 %q", tt.s, tt.cutset, got, tt.want)
			}
		})
	}
}

func TestStrTrimRight(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		cutset string
		want   string
	}{
		{"去除右侧字符", "helloxx", "x", "hello"},
		{"去除右侧空格", "a  ", " ", "a"},
		{"中文 cutset", "中文后缀", "后缀", "中文"},
		{"未匹配", "abc", "x", "abc"},
		{"cutset 为空", "abc", "", "abc"},
		{"空串", "", "x", ""},
		{"全部被裁剪", "xxx", "x", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrTrimRight(tt.s, tt.cutset); got != tt.want {
				t.Errorf("StrTrimRight(%q, %q) = %q，期望 %q", tt.s, tt.cutset, got, tt.want)
			}
		})
	}
}

func TestStrTrimAll(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"去除各类空白", " a b\tc\n", "abc"},
		{"全角空格", "你 好\u3000世", "你好世"},
		{"无空白", "abc", "abc"},
		{"空串", "", ""},
		{"全空白", "   \t\n", ""},
		{"中文字符间空格", "中 文", "中文"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrTrimAll(tt.s); got != tt.want {
				t.Errorf("StrTrimAll(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrToUpper(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"小写转大写", "hello", "HELLO"},
		{"含中文", "Hello 世界", "HELLO 世界"},
		{"空串", "", ""},
		{"非 ASCII 字母", "äöü", "ÄÖÜ"},
		{"已是数字与符号", "abc-123", "ABC-123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrToUpper(tt.s); got != tt.want {
				t.Errorf("StrToUpper(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrToLower(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"大写转小写", "HELLO", "hello"},
		{"含中文", "Hello 世界", "hello 世界"},
		{"空串", "", ""},
		{"非 ASCII 字母", "ÄÖÜ", "äöü"},
		{"含数字", "ABC123", "abc123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrToLower(tt.s); got != tt.want {
				t.Errorf("StrToLower(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrUcFirst(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"首字母小写", "hello", "Hello"},
		{"首字母已大写", "Hello", "Hello"},
		{"单字符", "h", "H"},
		{"空串", "", ""},
		{"中文首字符不变", "你好", "你好"},
		{"非 ASCII 字母", "äbc", "Äbc"},
		{"首字符为数字", "1abc", "1abc"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrUcFirst(tt.s); got != tt.want {
				t.Errorf("StrUcFirst(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrLcFirst(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"首字母大写", "Hello", "hello"},
		{"首字母已小写", "hello", "hello"},
		{"单字符", "H", "h"},
		{"空串", "", ""},
		{"中文首字符不变", "你好", "你好"},
		{"非 ASCII 字母", "Äbc", "äbc"},
		{"首字符为数字", "1ABC", "1ABC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrLcFirst(tt.s); got != tt.want {
				t.Errorf("StrLcFirst(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrLen(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{"空串", "", 0},
		{"ASCII 字符串", "abc", 3},
		{"中文字符", "你好", 2},
		{"中英混合", "a你b", 3},
		{"emoji 单 rune", "😀", 1},
		{"多字符混合", "你好abc", 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrLen(tt.s); got != tt.want {
				t.Errorf("StrLen(%q) = %d，期望 %d", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrSubStr(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		start  int
		length int
		want   string
	}{
		{"普通截取", "hello", 1, 3, "ell"},
		{"截取全部", "hello", 0, 5, "hello"},
		{"负下标视作零", "hello", -3, 2, "he"},
		{"长度为零", "hello", 1, 0, ""},
		{"长度为负", "hello", 1, -1, ""},
		{"超长长度截断", "hello", 4, 10, "o"},
		{"起始越界", "hello", 5, 2, ""},
		{"起始远超长度", "hello", 10, 2, ""},
		{"中文按 rune 截取", "你好世界", 1, 2, "好世"},
		{"空串", "", 0, 3, ""},
		{"emoji 不拆字节", "😀ab", 0, 1, "😀"},
		{"长度超出剩余", "hello", 0, 100, "hello"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrSubStr(tt.s, tt.start, tt.length); got != tt.want {
				t.Errorf("StrSubStr(%q, %d, %d) = %q，期望 %q", tt.s, tt.start, tt.length, got, tt.want)
			}
		})
	}
}

func TestStrReverse(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"ASCII 反转", "abc", "cba"},
		{"中文反转", "你好", "好你"},
		{"空串", "", ""},
		{"单字符", "a", "a"},
		{"emoji 按 rune 反转", "ab😀", "😀ba"},
		{"中英混合", "Hello 世界", "界世 olleH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrReverse(tt.s); got != tt.want {
				t.Errorf("StrReverse(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrRepeat(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{"重复三次", "ab", 3, "ababab"},
		{"中文重复", "中文", 2, "中文中文"},
		{"次数为零", "ab", 0, ""},
		{"次数为负", "ab", -2, ""},
		{"空串重复", "", 5, ""},
		{"重复一次", "a", 1, "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrRepeat(tt.s, tt.n); got != tt.want {
				t.Errorf("StrRepeat(%q, %d) = %q，期望 %q", tt.s, tt.n, got, tt.want)
			}
		})
	}
}

func TestStrIsNumeric(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"整数", "123", true},
		{"负数", "-1.5", true},
		{"小数", "3.14", true},
		{"科学计数法", "1e3", true},
		{"带前导空白", " 1", false},
		{"空串", "", false},
		{"非数字", "abc", false},
		{"数字后接字母", "12a", false},
		{"十六进制整数", "0x10", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrIsNumeric(tt.s); got != tt.want {
				t.Errorf("StrIsNumeric(%q) = %v，期望 %v", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrCamelCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"下划线与连字符", "user_name-test", "UserNameTest"},
		{"单词", "hello", "Hello"},
		{"空串", "", ""},
		{"下划线分隔", "hello_world", "HelloWorld"},
		{"空格分隔", "hello world", "HelloWorld"},
		{"重复分隔符", "user__name", "UserName"},
		{"首尾分隔符", "_user_", "User"},
		{"中文分段", "中文_测试", "中文测试"},
		{"数字开头分段", "123_abc", "123Abc"},
		{"已是驼峰", "alreadyCamel", "AlreadyCamel"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrCamelCase(tt.s); got != tt.want {
				t.Errorf("StrCamelCase(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}

func TestStrSnakeCase(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"驼峰转蛇形", "UserName", "user_name"},
		{"连续大写按单词边界", "HTTPServer", "http_server"},
		{"已是蛇形", "user_name", "user_name"},
		{"空串", "", ""},
		{"单大写字母", "A", "a"},
		{"全大写单词", "ABC", "abc"},
		{"缩写", "ID", "id"},
		{"数字后接大写", "user2Name", "user2_name"},
		{"中文原样", "中文", "中文"},
		{"多个缩写单词", "JSONDataAPI", "json_data_api"},
		{"结尾数字", "HTTPServer2", "http_server2"},
		{"空格转下划线", "user name", "user_name"},
		{"连字符转下划线", "user-name", "user_name"},
		{"已有下划线保留", "_private", "_private"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StrSnakeCase(tt.s); got != tt.want {
				t.Errorf("StrSnakeCase(%q) = %q，期望 %q", tt.s, got, tt.want)
			}
		})
	}
}
