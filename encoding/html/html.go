// Package html 提供基于 Go 标准库的 HTML 转义、反转义与标签清理工具函数。
//
// 本包不依赖任何第三方库，仅使用 html 与 regexp，能力与 GoFrame 的
// encoding/html 组件保持一致：
//   - Encode：把特殊字符转义为 HTML 实体，用于安全输出用户内容；
//   - Decode：把 HTML 实体还原为原始字符，用于展示已转义文本；
//   - StripTags：去除所有 HTML 标签，仅保留标签之间的纯文本。
//
// Encode 与 Decode 互为逆操作，但 StripTags 会丢弃标签本身的信息且不可还原，
// 若需保留原始结构请勿使用 StripTags。
package html

import (
	"html"
	"regexp"
)

// tagPattern 匹配任意 HTML 标签，包括开标签、闭标签与注释。
var tagPattern = regexp.MustCompile(`<[^>]*>`)

// Encode 使用标准库 html.EscapeString 转义 HTML 特殊字符。
//
// 会被转义的字符为 <、>、&、'、" 五个，其余字符（包括中文）原样保留，
// 转义结果可安全嵌入 HTML 文本或属性中，避免 XSS 注入。
//
// 示例：
//
//	s := html.Encode(`<script>alert("x")</script>`) // 尖括号与引号被转义为实体
func Encode(s string) string {
	return html.EscapeString(s)
}

// Decode 使用标准库 html.UnescapeString 还原 HTML 实体。
//
// 支持命名实体（如 &lt;、&amp;、&quot;）与数字实体（如 &#34;、&#x27;），
// 无法识别的实体保持原样，不会返回错误。
//
// 示例：
//
//	s := html.Decode("&lt;p&gt;你好&lt;/p&gt;") // s 为 "<p>你好</p>"
func Decode(s string) string {
	return html.UnescapeString(s)
}

// StripTags 使用正则表达式去除字符串中的所有 HTML 标签，仅保留标签内的文本。
//
// 标签内容（如 <script> 内的脚本）不会被删除，只是去掉标签本身；
// 不含标签的字符串原样返回。注意该实现基于正则，不适合解析复杂嵌套文档。
//
// 示例：
//
//	s := html.StripTags("<p>你好</p><br/>") // s 为 "你好"
func StripTags(s string) string {
	return tagPattern.ReplaceAllString(s, "")
}
