package xml

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

// address 是测试使用的嵌套结构体，覆盖字符串字段与 omitempty。
type address struct {
	City string `xml:"city"`
	Zip  string `xml:"zip,omitempty"`
}

// user 是测试使用的主结构体，覆盖 XMLName、属性、中文、嵌套与切片。
type user struct {
	XMLName xml.Name `xml:"user"`
	ID      int      `xml:"id,attr"`
	Name    string   `xml:"name"`
	Nick    string   `xml:"nick,omitempty"`
	Address address  `xml:"address"`
	Tags    []string `xml:"tags>tag"`
	Remark  string   `xml:"remark"`
}

// newTestUser 返回测试使用的用户数据，包含中文与 XML 特殊字符。
func newTestUser() user {
	return user{
		XMLName: xml.Name{Local: "user"},
		ID:      7,
		Name:    "张三 & 李四",
		Address: address{City: "北京", Zip: "100000"},
		Tags:    []string{"go", "xml"},
		Remark:  `引号 " 与单引号 ' 以及 <尖括号>`,
	}
}

func TestMarshalAndUnmarshal(t *testing.T) {
	original := newTestUser()

	data, err := Marshal(original)
	if err != nil {
		t.Fatalf("Marshal() 返回错误: %v", err)
	}
	text := string(data)
	for _, want := range []string{"<user id=\"7\">", "<name>张三 &amp; 李四</name>", "<city>北京</city>", "<tag>xml</tag>"} {
		if !strings.Contains(text, want) {
			t.Errorf("Marshal() 结果缺少 %q: %s", want, text)
		}
	}
	if strings.Contains(text, "<?xml") {
		t.Errorf("Marshal() 结果不应包含 XML 声明: %s", text)
	}

	var decoded user
	if err := Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() 返回错误: %v", err)
	}
	if !reflect.DeepEqual(decoded, original) {
		t.Errorf("往返结果不一致:\n得到 %#v\n期望 %#v", decoded, original)
	}

	t.Run("中文与特殊字符往返", func(t *testing.T) {
		input := `<user id="1"><name>中文&lt;标签&gt; &amp; "引号"</name><address><city>上海</city></address></user>`
		var got user
		if err := Unmarshal([]byte(input), &got); err != nil {
			t.Fatalf("Unmarshal() 返回错误: %v", err)
		}
		if want := "中文<标签> & \"引号\""; got.Name != want {
			t.Errorf("Name = %q, 期望 %q", got.Name, want)
		}
		if got.Address.City != "上海" {
			t.Errorf("Address.City = %q, 期望 上海", got.Address.City)
		}
		if got.ID != 1 {
			t.Errorf("ID = %d, 期望 1", got.ID)
		}
	})

	t.Run("omitempty 字段为空时不输出", func(t *testing.T) {
		empty := user{XMLName: xml.Name{Local: "user"}, Name: "n"}
		emptyData, err := Marshal(empty)
		if err != nil {
			t.Fatalf("Marshal() 返回错误: %v", err)
		}
		if strings.Contains(string(emptyData), "<nick>") || strings.Contains(string(emptyData), "<zip>") {
			t.Errorf("Marshal() 结果包含空字段: %s", emptyData)
		}
	})

	t.Run("非指针返回错误", func(t *testing.T) {
		var target user
		if err := Unmarshal([]byte(`<user><name>x</name></user>`), target); err == nil {
			t.Error("Unmarshal() 传入非指针未返回错误")
		}
		if err := Unmarshal([]byte(`<user><name>x</name></user>`), nil); err == nil {
			t.Error("Unmarshal() 传入 nil 未返回错误")
		}
	})
}

func TestMarshalIndent(t *testing.T) {
	data, err := MarshalIndent(newTestUser(), "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent() 返回错误: %v", err)
	}
	text := string(data)

	if !strings.Contains(text, "\n") {
		t.Errorf("MarshalIndent() 结果不含换行: %q", text)
	}
	for _, want := range []string{"\n  <name>张三 &amp; 李四</name>", "\n    <city>北京</city>", "\n    <tag>go</tag>"} {
		if !strings.Contains(text, want) {
			t.Errorf("MarshalIndent() 结果缺少 %q: %q", want, text)
		}
	}
	if strings.Contains(text, "\n<head>") {
		t.Errorf("MarshalIndent() 结果格式异常: %q", text)
	}

	var decoded user
	if err := Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal(MarshalIndent 结果) 返回错误: %v", err)
	}
	if !reflect.DeepEqual(decoded, newTestUser()) {
		t.Errorf("缩进结果往返不一致:\n得到 %#v\n期望 %#v", decoded, newTestUser())
	}

	t.Run("prefix 与 tab 缩进", func(t *testing.T) {
		padded, err := MarshalIndent(newTestUser(), ">>", "\t")
		if err != nil {
			t.Fatalf("MarshalIndent() 返回错误: %v", err)
		}
		for _, line := range strings.Split(strings.TrimRight(string(padded), "\n"), "\n") {
			if !strings.HasPrefix(line, ">>") {
				t.Errorf("行 %q 缺少 prefix %q", line, ">>")
			}
		}
		if !strings.Contains(string(padded), ">>\t<name>") {
			t.Errorf("MarshalIndent() 结果未使用 tab 缩进: %q", padded)
		}
	})
}

func TestEscape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "和号", input: "a&b", want: "a&amp;b"},
		{name: "小于号", input: "a<b", want: "a&lt;b"},
		{name: "大于号", input: "a>b", want: "a&gt;b"},
		{name: "单引号", input: "a'b", want: "a&#39;b"},
		{name: "双引号", input: `a"b`, want: "a&#34;b"},
		{name: "五个特殊字符", input: `&<>'"`, want: "&amp;&lt;&gt;&#39;&#34;"},
		{name: "混合文本", input: `a&b<c>d'e"f`, want: "a&amp;b&lt;c&gt;d&#39;e&#34;f"},
		{name: "中文与特殊字符", input: "中文 & 符号", want: "中文 &amp; 符号"},
		{name: "空字符串", input: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Escape(tt.input); got != tt.want {
				t.Errorf("Escape(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}

	t.Run("转义结果可被解析还原", func(t *testing.T) {
		const raw = `a & b < c > "d" 'e' 中文`
		var out struct {
			Value string `xml:",chardata"`
		}
		if err := Unmarshal([]byte("<value>"+Escape(raw)+"</value>"), &out); err != nil {
			t.Fatalf("Unmarshal(Escape 结果) 返回错误: %v", err)
		}
		if out.Value != raw {
			t.Errorf("还原结果 = %q, 期望 %q", out.Value, raw)
		}
	})
}

func TestUnmarshalInvalid(t *testing.T) {
	inputs := []string{
		"",
		"<user>",
		"<user><name>张三</name>",
		"not xml",
		"<user><name>a</name></userx>",
		"<user>&invalid;</user>",
	}
	for _, input := range inputs {
		var target user
		if err := Unmarshal([]byte(input), &target); err == nil {
			t.Errorf("Unmarshal(%q) 未返回错误", input)
		} else if !strings.Contains(err.Error(), "解析 XML 失败") {
			t.Errorf("Unmarshal(%q) 错误信息 = %q, 应包含中文前缀", input, err.Error())
		}
	}

	t.Run("根元素名不匹配", func(t *testing.T) {
		var target user
		err := Unmarshal([]byte(`<account><name>a</name></account>`), &target)
		if err == nil {
			t.Error("Unmarshal(根元素不匹配) 未返回错误")
		}
	})
}

func TestMarshalError(t *testing.T) {
	if _, err := Marshal(make(chan int)); err == nil {
		t.Error("Marshal(chan) 未返回错误")
	} else if !strings.Contains(err.Error(), "编码 XML 失败") {
		t.Errorf("Marshal(chan) 错误信息 = %q, 应包含中文前缀", err.Error())
	}

	if _, err := MarshalIndent(make(chan int), "", "  "); err == nil {
		t.Error("MarshalIndent(chan) 未返回错误")
	}
}

func TestDecode(t *testing.T) {
	const input = `<user id="3"><name>李四</name><address><city>广州</city></address><tags><tag>a</tag></tags></user>`

	var fromUnmarshal user
	if err := Unmarshal([]byte(input), &fromUnmarshal); err != nil {
		t.Fatalf("Unmarshal() 返回错误: %v", err)
	}
	var fromDecode user
	if err := Decode([]byte(input), &fromDecode); err != nil {
		t.Fatalf("Decode() 返回错误: %v", err)
	}
	if !reflect.DeepEqual(fromDecode, fromUnmarshal) {
		t.Errorf("Decode() 与 Unmarshal() 结果不一致:\nDecode %#v\nUnmarshal %#v", fromDecode, fromUnmarshal)
	}
	if fromDecode.Name != "李四" || fromDecode.Address.City != "广州" {
		t.Errorf("Decode() 解析结果异常: %#v", fromDecode)
	}

	t.Run("非法 XML 与 Unmarshal 一致返回错误", func(t *testing.T) {
		var target user
		err := Decode([]byte("<user>"), &target)
		if err == nil {
			t.Fatal("Decode(非法 XML) 未返回错误")
		}
		if !strings.Contains(err.Error(), "解析 XML 失败") {
			t.Errorf("Decode() 错误信息 = %q, 应包含中文前缀", err.Error())
		}
	})

	t.Run("Decode 结果可再次 Marshal", func(t *testing.T) {
		data, err := Marshal(fromDecode)
		if err != nil {
			t.Fatalf("Marshal() 返回错误: %v", err)
		}
		var roundTripped user
		if err := Decode(data, &roundTripped); err != nil {
			t.Fatalf("Decode() 返回错误: %v", err)
		}
		if !reflect.DeepEqual(roundTripped, fromDecode) {
			t.Errorf("Decode 往返结果不一致:\n得到 %#v\n期望 %#v", roundTripped, fromDecode)
		}
	})
}
