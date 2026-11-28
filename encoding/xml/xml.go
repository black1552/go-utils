// Package xml 提供基于 Go 标准库 encoding/xml 的 XML 编码、解码与转义工具函数。
//
// 本包不依赖任何第三方库，仅使用 encoding/xml、bytes 与 fmt，是标准库 XML
// 能力的轻量封装，用于统一项目中的 XML 处理入口：
//   - Marshal：把 Go 值编码为 XML 字节切片；
//   - MarshalIndent：把 Go 值编码为带缩进的多行 XML 字节切片；
//   - Unmarshal：把 XML 字节切片解析到 Go 值；
//   - Decode：Unmarshal 的同义函数，兼容不同命名习惯；
//   - Escape：转义 XML 特殊字符，便于拼接文本节点或属性值。
//
// 结构体字段的命名与嵌套规则完全遵循 encoding/xml 的 tag 语义（如
// `xml:"name"`、`xml:"item,attr"`、`xml:"parent>child"`），`xml:"-"` 表示忽略该字段。
// Marshal 与 Unmarshal 互为逆操作，但 XML 不保留类型信息，往返结果取决于目标
// 结构体的字段类型：例如文本 "abc" 解码到 int 字段时会返回错误。
package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
)

// Marshal 使用标准库 xml.Marshal 把 v 编码为 XML 字节切片。
//
// 编码结果不含 XML 声明（如 <?xml version="1.0"?>）与换行，需自行追加；
// v 的根元素名取自结构体类型名或 XMLName 字段。v 包含不支持的类型
// （如 chan、func）时返回错误，错误信息以中文前缀说明。
//
// 示例：
//
//	data, err := xml.Marshal(struct {
//		XMLName xml.Name `xml:"user"`
//		Name    string   `xml:"name"`
//	}{Name: "gopher"})
//	fmt.Println(string(data), err) // <user><name>gopher</name></user> <nil>
func Marshal(v any) ([]byte, error) {
	data, err := xml.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("编码 XML 失败：%w", err)
	}
	return data, nil
}

// MarshalIndent 使用标准库 xml.MarshalIndent 把 v 编码为带缩进的多行 XML。
//
// prefix 会加在每一行之前，indent 用于每个嵌套层级，通常传入 "" 与 "  "
// 或 "" 与 "\t"。编码结果以换行结尾，不含 XML 声明；缩进只影响可读性，
// 不改变元素内容与 Unmarshal 的结果。编码失败时返回错误。
//
// 示例：
//
//	type user struct {
//		XMLName xml.Name `xml:"user"`
//		Name    string   `xml:"name"`
//	}
//	data, err := xml.MarshalIndent(user{Name: "gopher"}, "", "  ")
//	// data 为 "<user>\n  <name>gopher</name>\n</user>"
//	fmt.Println(err) // <nil>
func MarshalIndent(v any, prefix, indent string) ([]byte, error) {
	data, err := xml.MarshalIndent(v, prefix, indent)
	if err != nil {
		return nil, fmt.Errorf("编码 XML 失败：%w", err)
	}
	return data, nil
}

// Unmarshal 使用标准库 xml.Unmarshal 把 XML 数据解析到 v 指向的值。
//
// v 必须是非 nil 指针，解析结果覆盖原有内容；字段匹配规则遵循 encoding/xml：
// 元素名对应字段名或 xml tag，大小写敏感，可用 ",attr" 读取属性、
// "parent>child" 读取嵌套路径。data 不是合法 XML 时返回错误，例如标签未闭合、
// 缺少根元素或存在非法字符。
//
// 示例：
//
//	var user struct {
//		Name string `xml:"name"`
//	}
//	err := xml.Unmarshal([]byte(`<user><name>gopher</name></user>`), &user)
//	fmt.Println(user.Name, err) // gopher <nil>
func Unmarshal(data []byte, v any) error {
	if err := xml.Unmarshal(data, v); err != nil {
		return fmt.Errorf("解析 XML 失败：%w", err)
	}
	return nil
}

// Escape 使用标准库 xml.EscapeText 的规则转义 XML 特殊字符。
//
// 会被转义的字符为 &、<、>、'、" 五个，分别变为 &amp;、&lt;、&gt;、
// &#39;、&#34;；此外制表符、换行符与回车符也会转为数字字符引用
// （&#x9;、&#xA;、&#xD;），其余字符（包括中文）原样保留。
//
// 示例：
//
//	s := xml.Escape(`a & b < c > d "e" 'f'`) // a &amp; b &lt; c &gt; d &#34;e&#34; &#39;f&#39;
func Escape(s string) string {
	var buf bytes.Buffer
	// bytes.Buffer 的写入不会失败，EscapeText 的错误在此可以忽略。
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

// Decode 把 XML 数据解析到 v 指向的值，语义与 Unmarshal 完全一致。
//
// 提供该函数是为了兼容习惯使用 Decode 命名的调用方，两者实现与错误信息相同，
// 可互相替换；data 不是合法 XML 时返回错误。
//
// 示例：
//
//	var user struct {
//		Name string `xml:"name"`
//	}
//	err := xml.Decode([]byte(`<user><name>gopher</name></user>`), &user)
//	fmt.Println(user.Name, err) // gopher <nil>
func Decode(content []byte, v any) error {
	return Unmarshal(content, v)
}
