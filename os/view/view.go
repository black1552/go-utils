// Package view 基于标准库 text/template 提供视图模板的解析与渲染能力。
//
// 视图既可以从模板文件批量加载（New），也可以从字符串直接解析（Parse）；
// 渲染结果既可以返回为字符串（Render），也可以直接写入 io.Writer（RenderTo）。
// View 创建后只读，可以被多个 goroutine 并发渲染。
//
// 示例：
//
//	view, err := view.New("templates/index.html")
//	text, err := view.Render("index.html", map[string]any{"Name": "张三"})
package view

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"text/template"
)

// View 封装一个已解析的模板集合，按模板名查找并渲染。
//
// View 不缓存渲染结果，每次调用都会重新执行模板；模板集合本身在创建后不再
// 修改，因此并发调用 Render 或 RenderTo 是安全的。
//
// 示例：
//
//	view, err := view.New("templates/index.html")
//	text, err := view.Render("index.html", nil)
type View struct {
	tpl *template.Template
}

// New 解析 patterns 指定的模板文件并创建视图。
//
// 模板名默认为文件的基础名称（不含目录部分），也可以在模板中通过
// {{define "名称"}} 定义额外的关联模板。patterns 为空或任意文件解析失败时
// 返回错误。
//
// 示例：
//
//	view, err := view.New("templates/index.html")
func New(patterns ...string) (*View, error) {
	tpl, err := template.ParseFiles(patterns...)
	if err != nil {
		return nil, fmt.Errorf("view: 解析模板文件失败: %w", err)
	}
	return &View{tpl: tpl}, nil
}

// Parse 以 name 为模板名解析 content 并创建视图。
//
// content 中可以包含 {{define "其它名称"}} 定义的关联模板；语法错误时返回
// 错误。Parse 无需读写文件，适合模板内容来自配置或数据库的场景。
//
// 示例：
//
//	view, err := view.Parse("hello", "你好，{{.Name}}！")
func Parse(name, content string) (*View, error) {
	tpl, err := template.New(name).Parse(content)
	if err != nil {
		return nil, fmt.Errorf("view: 解析模板 %q 失败: %w", name, err)
	}
	return &View{tpl: tpl}, nil
}

// Render 渲染名为 name 的模板并返回结果字符串。
//
// 模板不存在、视图未初始化或执行失败时返回中文错误；失败时返回空字符串。
//
// 示例：
//
//	text, err := view.Render("hello", map[string]any{"Name": "张三"})
func (v *View) Render(name string, data any) (string, error) {
	var builder strings.Builder
	if err := v.RenderTo(&builder, name, data); err != nil {
		return "", err
	}
	return builder.String(), nil
}

// RenderTo 渲染名为 name 的模板并将结果写入 w。
//
// 模板不存在、w 为空、视图未初始化或执行失败时返回中文错误。
// 执行失败时可能有部分内容已经写入 w。
//
// 示例：
//
//	err := view.RenderTo(os.Stdout, "hello", map[string]any{"Name": "张三"})
func (v *View) RenderTo(w io.Writer, name string, data any) error {
	if v == nil || v.tpl == nil {
		return errors.New("view: 视图未初始化，请使用 New 或 Parse 创建")
	}
	if w == nil {
		return errors.New("view: 输出目标不能为空")
	}
	tpl := v.tpl.Lookup(name)
	if tpl == nil {
		return fmt.Errorf("view: 模板 %q 不存在", name)
	}
	if err := tpl.Execute(w, data); err != nil {
		return fmt.Errorf("view: 渲染模板 %q 失败: %w", name, err)
	}
	return nil
}
