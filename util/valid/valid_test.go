package valid

import "testing"

func TestRequired(t *testing.T) {
	var nilPtr *int
	nonzero := 1
	cases := []struct {
		name  string
		value any
		want  bool
	}{
		{"nil", nil, false},
		{"空字符串", "", false},
		{"空格字符串", " ", true},
		{"中文", "张三", true},
		{"零值整数", 0, false},
		{"非零整数", 1, true},
		{"零值浮点", 0.0, false},
		{"非零浮点", 0.5, true},
		{"零值无符号整数", uint(0), false},
		{"非零无符号整数", uint(1), true},
		{"零值复数", complex(0, 0), false},
		{"非零复数", complex(1, 2), true},
		{"false", false, false},
		{"true", true, true},
		{"nil 切片", []int(nil), false},
		{"空切片", []int{}, false},
		{"非空切片", []int{0}, true},
		{"空字节切片", []byte{}, false},
		{"nil map", map[string]int(nil), false},
		{"空 map", map[string]int{}, false},
		{"非空 map", map[string]int{"a": 0}, true},
		{"零长数组", [0]int{}, false},
		{"全零数组", [2]int{}, false},
		{"非零数组", [2]int{0, 1}, true},
		{"nil 指针", nilPtr, false},
		{"非 nil 指针", &nonzero, true},
		{"零值结构体", struct{}{}, false},
		{"非零结构体", struct{ Name string }{"张三"}, true},
		{"空通道", make(chan int), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Required(c.value); got != c.want {
				t.Errorf("Required(%#v) = %v，期望 %v", c.value, got, c.want)
			}
		})
	}
}

func TestEmail(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"常用邮箱", "test@example.com", true},
		{"带子域名与加号", "user.name+tag@mail.example.co.uk", true},
		{"中文显示名", "张三 <test@example.com>", false},
		{"带尖括号", "<test@example.com>", false},
		{"空字符串", "", false},
		{"缺少 @", "not-an-email", false},
		{"缺少域名", "user@", false},
		{"含空格", "test @example.com", false},
		{"多余字符", "test@example.com extra", false},
		{"中文邮箱", "中文@example.com", true},
		{"中文内容", "中文", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Email(c.input); got != c.want {
				t.Errorf("Email(%q) = %v，期望 %v", c.input, got, c.want)
			}
		})
	}
}

func TestPhone(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"移动号段", "13800138000", true},
		{"联通号段", "15012345678", true},
		{"电信号段", "19912345678", true},
		{"空字符串", "", false},
		{"非 1 开头", "23800138000", false},
		{"第二位为 2", "12800138000", false},
		{"只有 10 位", "1380013800", false},
		{"多出 1 位", "138001380001", false},
		{"末位为字母", "1380013800a", false},
		{"带国际区号", "+8613800138000", false},
		{"前后有空格", " 13800138000", false},
		{"中文", "手机号", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Phone(c.input); got != c.want {
				t.Errorf("Phone(%q) = %v，期望 %v", c.input, got, c.want)
			}
		})
	}
}

func TestURL(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"https 地址", "https://example.com", true},
		{"带端口路径查询与锚点", "http://example.com:8080/path?q=1#top", true},
		{"ftp 协议", "ftp://files.example.com/a", true},
		{"中文域名", "https://例子.中国", true},
		{"空字符串", "", false},
		{"缺少协议", "example.com", false},
		{"只有协议", "https://", false},
		{"缺少主机", "http:///path", false},
		{"协议相对地址", "//example.com", false},
		{"mailto 地址", "mailto:test@example.com", false},
		{"中文内容", "中文", false},
		{"非法协议前缀", "://bad", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := URL(c.input); got != c.want {
				t.Errorf("URL(%q) = %v，期望 %v", c.input, got, c.want)
			}
		})
	}
}

func TestIP(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"回环 IPv4", "127.0.0.1", true},
		{"任意地址 IPv4", "0.0.0.0", true},
		{"局域网 IPv4", "192.168.1.1", true},
		{"IPv6 回环", "::1", true},
		{"IPv6 文档地址", "2001:db8::1", true},
		{"空字符串", "", false},
		{"IPv4 越界", "256.1.1.1", false},
		{"IPv4 位数不足", "1.2.3", false},
		{"IPv4 位数过多", "1.2.3.4.5", false},
		{"主机名", "localhost", false},
		{"中文", "中文", false},
		{"IPv6 写法错误", "2001:db8:::1", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IP(c.input); got != c.want {
				t.Errorf("IP(%q) = %v，期望 %v", c.input, got, c.want)
			}
		})
	}
}

func TestLength(t *testing.T) {
	cases := []struct {
		name string
		s    string
		min  int
		max  int
		want bool
	}{
		{"空串范围 0 到 0", "", 0, 0, true},
		{"空串范围 1 到 5", "", 1, 5, false},
		{"中文两个字符", "中文", 2, 2, true},
		{"中文按 rune 而非字节", "你好世", 3, 3, true},
		{"emoji 计为 1 个字符", "a😀b", 3, 3, true},
		{"空格也算字符", "   ", 3, 3, true},
		{"命中下边界", "abc", 3, 5, true},
		{"命中上边界", "abcde", 1, 5, true},
		{"低于下边界", "ab", 3, 5, false},
		{"高于上边界", "abcdef", 1, 5, false},
		{"min 为负按 0 处理", "abc", -1, 3, true},
		{"min 为负且空串", "", -5, 3, true},
		{"max 为负表示不限", "很长的中文字符串", 1, -1, true},
		{"max 为负且命中 min", "abc", 3, -1, true},
		{"max 为负但低于 min", "ab", 3, -1, false},
		{"min 大于 max", "abc", 4, 2, false},
		{"min 大于 max 且空串", "", 1, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Length(c.s, c.min, c.max); got != c.want {
				t.Errorf("Length(%q, %d, %d) = %v，期望 %v", c.s, c.min, c.max, got, c.want)
			}
		})
	}
}

func TestRegex(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		s       string
		want    bool
	}{
		{"纯数字命中", `^\d+$`, "12345", true},
		{"纯数字未命中", `^\d+$`, "123a", false},
		{"中文命中", `^[\p{Han}]+$`, "中文校验", true},
		{"中文夹杂字母未命中", `^[\p{Han}]+$`, "中文a", false},
		{"空串匹配", `^$`, "", true},
		{"空串不匹配", `^$`, "x", false},
		{"非法正则", `[`, "任意", false},
		{"非法正则空串", `(`, "", false},
		{"空模式匹配任意内容", "", "任意内容", true},
		{"部分匹配", "abc", "xxabcxx", true},
		{"大小写敏感", `^[a-z]+$`, "ABC", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Regex(c.pattern, c.s); got != c.want {
				t.Errorf("Regex(%q, %q) = %v，期望 %v", c.pattern, c.s, got, c.want)
			}
		})
	}
}

func TestIn(t *testing.T) {
	cases := []struct {
		name    string
		value   any
		allowed []any
		want    bool
	}{
		{"字符串命中", "b", []any{"a", "b", "c"}, true},
		{"字符串未命中", "d", []any{"a", "b", "c"}, false},
		{"中文命中", "中文", []any{"中文", "英文"}, true},
		{"空字符串命中", "", []any{""}, true},
		{"整数命中", 1, []any{1, 2, 3}, true},
		{"整数未命中", 4, []any{1, 2, 3}, false},
		{"int64 与 int 不相等", int64(1), []any{1, 2}, false},
		{"浮点与整数不相等", 1.0, []any{1}, false},
		{"切片深比较相等", []int{1, 2}, []any{[]int{1, 2}}, true},
		{"切片深比较不等", []int{1, 2}, []any{[]int{2, 1}}, false},
		{"nil 命中", nil, []any{nil}, true},
		{"nil 未命中", nil, []any{0, ""}, false},
		{"布尔命中", true, []any{false, true}, true},
		{"没有候选值", "a", nil, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := In(c.value, c.allowed...); got != c.want {
				t.Errorf("In(%#v, %#v) = %v，期望 %v", c.value, c.allowed, got, c.want)
			}
		})
	}
}

func TestIntRange(t *testing.T) {
	cases := []struct {
		name  string
		value int
		min   int
		max   int
		want  bool
	}{
		{"命中下边界", 0, 0, 100, true},
		{"命中上边界", 100, 0, 100, true},
		{"区间内", 50, 0, 100, true},
		{"低于下边界", -1, 0, 100, false},
		{"高于上边界", 101, 0, 100, false},
		{"负数区间内", -10, -20, -5, true},
		{"负数区间外", -21, -20, -5, false},
		{"单点区间命中", 5, 5, 5, true},
		{"单点区间未命中", 6, 5, 5, false},
		{"min 大于 max", 5, 10, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IntRange(c.value, c.min, c.max); got != c.want {
				t.Errorf("IntRange(%d, %d, %d) = %v，期望 %v", c.value, c.min, c.max, got, c.want)
			}
		})
	}
}

func TestIDCard(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  bool
	}{
		{"末位为数字", "110101199003077518", true},
		{"末位为大写 X", "11010119900307751X", true},
		{"末位为小写 x", "11010119900307751x", true},
		{"只有 17 位", "11010119900307751", false},
		{"多出 1 位", "1101011990030775180", false},
		{"末位为其他字母", "11010119900307751Y", false},
		{"中间含字母", "1101011990030775X8", false},
		{"空字符串", "", false},
		{"中文", "中文", false},
		{"前导空格", " 110101199003077518", false},
		{"末位空格", "11010119900307751 ", false},
		{"全角数字", "１１０１０１１９９００３０７７５１", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := IDCard(c.input); got != c.want {
				t.Errorf("IDCard(%q) = %v，期望 %v", c.input, got, c.want)
			}
		})
	}
}
