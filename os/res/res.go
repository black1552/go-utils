// Package res 基于标准库 io/fs 提供只读资源读取封装。
//
// Resource 将 fs.FS 与一个根目录组合在一起，Get、GetContent、Exists、
// List 接收的路径都相对于该根目录。路径拼接统一使用 path.Join，因此
// 资源路径始终使用 / 分隔，Windows 风格的反斜杠也会被转换为 /；root
// 的前导 / 会被忽略，以符合 io/fs 对合法路径的要求。path.Join 会清理
// 路径中的 "." 与 ".."，调用方不应把包含 ".." 的不可信路径交给本包。
//
// 本包只依赖标准库，fstest.MapFS、os.DirFS、embed.FS 等任意 io/fs
// 实现均可使用。Resource 不包含可变状态，可被多个 goroutine 并发使用。
//
// 示例：
//
//	fsys := os.DirFS("assets")
//	res := res.New(fsys, "config")
//	data, err := res.Get("app.yaml")
package res

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// Resource 表示以 root 为根目录的只读资源集合。
//
// Resource 由 New 创建，零值不可直接使用；fsys 为 nil 时读取操作返回
// 错误，Exists 返回 false。
//
// 示例：
//
//	res := res.New(os.DirFS("assets"), "config")
//	ok := res.Exists("app.yaml")
type Resource struct {
	fsys fs.FS  // 底层文件系统
	root string // 规范化后的根目录，使用 / 分隔且无前导 /
}

// New 使用给定的文件系统与根目录创建 Resource。
//
// root 会被规范化为 / 分隔且不带前导 / 的路径，空字符串或 "." 表示以
// 文件系统根目录为根。fsys 可以为 nil，此时所有读取操作返回错误。
// New 不会访问文件系统，根目录不存在也不会报错，具体错误在读取时返回。
//
// 示例：
//
//	res := res.New(os.DirFS("assets"), "templates")
func New(fsys fs.FS, root string) *Resource {
	return &Resource{fsys: fsys, root: normalize(root)}
}

// Get 读取 name 对应的文件内容。
//
// name 相对于 Resource 的根目录，返回的字节切片由调用方持有。读取失败
// 时返回中文错误，并通过 %w 保留原始错误，因此可以用
// errors.Is(err, fs.ErrNotExist) 判断文件是否存在。
//
// 示例：
//
//	data, err := res.Get("config/app.yaml")
//	if err != nil {
//		log.Fatal(err)
//	}
func (r *Resource) Get(name string) ([]byte, error) {
	if r == nil || r.fsys == nil {
		return nil, errors.New("res: 资源文件系统未初始化")
	}
	p := r.fullPath(name)
	data, err := fs.ReadFile(r.fsys, p)
	if err != nil {
		return nil, fmt.Errorf("读取资源 %q 失败: %w", p, err)
	}
	return data, nil
}

// GetContent 读取 name 对应的文件内容并以字符串返回。
//
// 行为与 Get 一致，读取失败时返回中文错误，错误可通过
// errors.Is(err, fs.ErrNotExist) 判断是否为文件不存在。
//
// 示例：
//
//	content, err := res.GetContent("config/app.yaml")
//	if err != nil {
//		log.Fatal(err)
//	}
func (r *Resource) GetContent(name string) (string, error) {
	data, err := r.Get(name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Exists 判断 name 对应的路径是否存在。
//
// 文件与目录都视为存在；Resource 的 fsys 为 nil 或路径不存在时返回
// false。该判断基于一次 fs.Stat，调用方随后读取时仍可能因权限等原因
// 失败。
//
// 示例：
//
//	if res.Exists("config/app.yaml") {
//		fmt.Println("配置文件存在")
//	}
func (r *Resource) Exists(name string) bool {
	if r == nil || r.fsys == nil {
		return false
	}
	_, err := fs.Stat(r.fsys, r.fullPath(name))
	return err == nil
}

// List 返回 dir 目录下所有条目的名称，包含文件与子目录。
//
// 名称由 fs.ReadDir 提供，按文件名排序，不包含路径前缀。读取失败时返回
// 中文错误，并通过 %w 保留原始错误。
//
// 示例：
//
//	names, err := res.List("config")
//	if err != nil {
//		log.Fatal(err)
//	}
func (r *Resource) List(dir string) ([]string, error) {
	if r == nil || r.fsys == nil {
		return nil, errors.New("res: 资源文件系统未初始化")
	}
	p := r.fullPath(dir)
	entries, err := fs.ReadDir(r.fsys, p)
	if err != nil {
		return nil, fmt.Errorf("读取目录 %q 失败: %w", p, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, nil
}

// fullPath 把资源路径拼接到根目录，结果使用 / 分隔且不带前导 /。
// 空根目录下的空路径映射为 io/fs 的根路径 "."，而不是不合法的空字符串。
func (r *Resource) fullPath(name string) string {
	joined := strings.TrimPrefix(path.Join(r.root, normalize(name)), "/")
	if joined == "" {
		return "."
	}
	return joined
}

// normalize 把反斜杠转换为 / 并用 path.Clean 清理，"." 与 "/" 视为空路径。
func normalize(p string) string {
	cleaned := path.Clean(strings.ReplaceAll(p, "\\", "/"))
	if cleaned == "." || cleaned == "/" {
		return ""
	}
	return strings.TrimPrefix(cleaned, "/")
}
