// Package valid 提供常用的数据校验函数。
package valid

import (
	"net"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"unicode/utf8"
)

// 本文件基于 Go 标准库实现与 GoFrame util/valid 常用规则对应的基础校验函数：
//   - Required：必填校验；
//   - Email、Phone、URL、IP、IDCard：格式校验；
//   - Length、Regex、In、IntRange：长度、正则、枚举与数值范围校验。
//
// 所有函数只做格式层面的判断，返回 true 表示校验通过。

var (
	// phoneRegexp 匹配中国大陆手机号：1 开头，第二位为 3-9，共 11 位数字。
	phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)
	// idCardRegexp 匹配 18 位身份证号：17 位数字加末位数字或 X/x。
	idCardRegexp = regexp.MustCompile(`^\d{17}[\dXx]$`)
)

// Required 判断 value 是否已填写。
//
// 以下情况视为未填写并返回 false：
//   - nil 或类型化 nil（nil 指针、nil 切片、nil map 等）；
//   - 空字符串；
//   - 长度为 0 的切片、map、通道，以及长度为 0 或所有元素均为零值的数组；
//   - false；
//   - 数值 0、复数 0；
//   - 零值结构体。
//
// 非 nil 指针只要指向的目标存在即视为已填写，不会深入判断它指向的值。
//
// 示例：
//
//	valid.Required("张三")   // true
//	valid.Required("")       // false
//	valid.Required([]int{})  // false
//	valid.Required(false)    // false
//	valid.Required(0)        // false
//	valid.Required([]int{1}) // true
func Required(value any) bool {
	if value == nil {
		return false
	}
	return !isEmptyValue(reflect.ValueOf(value))
}

// isEmptyValue 判断 reflect.Value 是否为空，判空规则见 Required。
func isEmptyValue(rv reflect.Value) bool {
	if !rv.IsValid() {
		return true
	}
	switch rv.Kind() {
	case reflect.Bool:
		return !rv.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return rv.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return rv.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return rv.Float() == 0
	case reflect.Complex64, reflect.Complex128:
		return rv.Complex() == 0
	case reflect.String, reflect.Slice, reflect.Map, reflect.Chan:
		return rv.Len() == 0
	case reflect.Array:
		return rv.Len() == 0 || rv.IsZero()
	case reflect.Struct:
		return rv.IsZero()
	case reflect.Interface, reflect.Pointer, reflect.Func, reflect.UnsafePointer:
		return rv.IsNil()
	default:
		return false
	}
}

// Email 判断 s 是否为合法的电子邮箱地址。
//
// 使用 net/mail 解析，只有解析结果中的地址与输入完全一致时才返回 true，
// 因此 "张三 <test@example.com>" 这类带显示名或带尖括号的写法不会被接受。
//
// 示例：
//
//	valid.Email("test@example.com") // true
//	valid.Email("not-an-email")     // false
func Email(s string) bool {
	addr, err := mail.ParseAddress(s)
	if err != nil {
		return false
	}
	return addr.Address == s
}

// Phone 判断 s 是否为中国大陆手机号。
//
// 规则为 1 开头、第二位是 3-9、共 11 位数字，不支持国际区号与分隔符。
//
// 示例：
//
//	valid.Phone("13800138000") // true
//	valid.Phone("12800138000") // false
func Phone(s string) bool {
	return phoneRegexp.MatchString(s)
}

// URL 判断 s 是否为合法的 URL。
//
// 使用 url.Parse 解析，Scheme 与 Host 均非空时才返回 true；
// 因此 "example.com"、"https://" 等缺少协议或主机的写法不会被接受。
//
// 示例：
//
//	valid.URL("https://example.com") // true
//	valid.URL("example.com")         // false
func URL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return u.Scheme != "" && u.Host != ""
}

// IP 判断 s 是否为合法的 IPv4 或 IPv6 地址。
//
// 使用 net.ParseIP 解析，支持标准点分十进制与 IPv6 写法，不支持带端口或掩码的地址。
//
// 示例：
//
//	valid.IP("127.0.0.1") // true
//	valid.IP("::1")       // true
//	valid.IP("256.1.1.1") // false
func IP(s string) bool {
	return net.ParseIP(s) != nil
}

// Length 判断字符串 s 按 rune 计算的长度是否在 [min, max] 闭区间内。
//
// min 小于 0 时按 0 处理；max 小于 0 表示不限制上限。
// 长度按 Unicode 字符计算，一个中文字符或 emoji 都计为 1。
//
// 示例：
//
//	valid.Length("中文", 2, 2)   // true
//	valid.Length("abc", -1, 3)  // true
//	valid.Length("abcd", 1, 3)  // false
func Length(s string, min, max int) bool {
	if min < 0 {
		min = 0
	}
	n := utf8.RuneCountInString(s)
	if n < min {
		return false
	}
	if max >= 0 && n > max {
		return false
	}
	return true
}

// Regex 判断字符串 s 是否匹配正则表达式 pattern。
//
// 只有 pattern 编译成功并且 s 命中该正则时才返回 true；pattern 非法时返回 false。
//
// 示例：
//
//	valid.Regex(`^\d+$`, "12345")                          // true
//	valid.Regex(`^\d+$`, "123a")                           // false
//	valid.Regex(`^[\p{Han}]+$`, "中文")                     // true
//	valid.Regex(`[`, "任意")                                // false
func Regex(pattern, s string) bool {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(s)
}

// In 判断 value 是否位于 allowed 候选项中。
//
// 比较使用 reflect.DeepEqual，要求类型与值都一致：int(1) 与 int64(1) 不相等，
// 两个元素相同的切片则视为相等。allowed 为空时返回 false。
//
// 示例：
//
//	valid.In("b", "a", "b", "c")       // true
//	valid.In(int64(1), 1, 2)           // false
//	valid.In([]int{1, 2}, []int{1, 2}) // true
//	valid.In(nil, nil)                 // true
func In(value any, allowed ...any) bool {
	for _, item := range allowed {
		if reflect.DeepEqual(value, item) {
			return true
		}
	}
	return false
}

// IntRange 判断整数 value 是否在 [min, max] 闭区间内。
//
// 示例：
//
//	valid.IntRange(0, 0, 100)   // true
//	valid.IntRange(100, 0, 100) // true
//	valid.IntRange(101, 0, 100) // false
func IntRange(value, min, max int) bool {
	return value >= min && value <= max
}

// IDCard 判断 s 是否为 18 位身份证号格式。
//
// 要求 17 位数字加末位数字或 X/x；本函数只校验格式，
// 不校验校验位、出生日期与地区码是否正确。
//
// 示例：
//
//	valid.IDCard("110101199003077518") // true
//	valid.IDCard("11010119900307751X") // true
//	valid.IDCard("11010119900307751")  // false
func IDCard(s string) bool {
	return idCardRegexp.MatchString(s)
}
