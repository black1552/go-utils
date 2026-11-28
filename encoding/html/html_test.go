package html_test

import (
	"testing"

	"github.com/black1552/go-utils/encoding/html"
)

// TestEncodeDecodeRoundTrip 验证 Encode 与 Decode 互为逆操作，覆盖脚本、引号与中文。
func TestEncodeDecodeRoundTrip(t *testing.T) {
	values := []string{
		`<script>alert("xss")</script>`,
		`<a href="https://example.com/?a=1&b=2">链接</a>`,
		`单引号 ' 与双引号 " 都要转义`,
		`中文与符号 <>&'"，混合测试`,
		`<div class='box'>你好，世界！</div>`,
		"",
		`纯文本没有特殊字符`,
	}
	for _, v := range values {
		encoded := html.Encode(v)
		if decoded := html.Decode(encoded); decoded != v {
			t.Errorf("往返失败：原值 %q，编码 %q，解码 %q", v, encoded, decoded)
		}
	}
}

// TestEncodeEscapesSpecials 验证五个特殊字符被转义为 HTML 实体。
func TestEncodeEscapesSpecials(t *testing.T) {
	got := html.Encode(`<>&'"`)
	want := "&lt;&gt;&amp;&#39;&#34;"
	if got != want {
		t.Errorf("Encode(`<>&'\"`) = %q，期望 %q", got, want)
	}

	// 中文不属于需要转义的字符，原样保留。
	if got := html.Encode("中文"); got != "中文" {
		t.Errorf("Encode(中文) = %q，期望原样保留", got)
	}

	// <script> 标签必须整体被转义，不能再出现可执行的尖括号。
	encoded := html.Encode("<script>alert(1)</script>")
	if encoded == "" || containsAny(encoded, "<", ">") {
		t.Errorf("Encode 后仍包含尖括号：%q", encoded)
	}
}

// TestDecodeEntities 验证命名实体与数字实体均可还原。
func TestDecodeEntities(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"&lt;p&gt;你好&lt;/p&gt;", "<p>你好</p>"},
		{"&quot;引用&quot;", `"引用"`},
		{"&#34;&#39;", `"'`},
		{"&amp;lt;", "&lt;"},
		{"无实体文本", "无实体文本"},
	}
	for _, c := range cases {
		if got := html.Decode(c.in); got != c.want {
			t.Errorf("Decode(%q) = %q，期望 %q", c.in, got, c.want)
		}
	}
}

// TestStripTags 验证去除标签并保留文本。
func TestStripTags(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"段落与换行标签", "<p>你好</p><br/>世界", "你好世界"},
		{"嵌套标签", "<div><span>文本</span></div>", "文本"},
		{"带属性标签", `<a href="https://example.com">链接</a>`, "链接"},
		{"脚本标签保留内容", `<script>alert(1)</script>`, "alert(1)"},
		{"自闭合标签", "前<img src=\"a.png\"/>后", "前后"},
		{"只含标签", "<div></div>", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := html.StripTags(c.in); got != c.want {
				t.Errorf("StripTags(%q) = %q，期望 %q", c.in, got, c.want)
			}
		})
	}
}

// TestStripTagsWithoutTag 验证无标签字符串保持不变。
func TestStripTagsWithoutTag(t *testing.T) {
	values := []string{
		"纯文本内容",
		"中文、标点，以及 123 数字",
		"",
	}
	for _, v := range values {
		if got := html.StripTags(v); got != v {
			t.Errorf("StripTags(%q) = %q，期望不变", v, got)
		}
	}
}

// containsAny 判断 s 中是否包含任意一个子串。
func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
	}
	return false
}
