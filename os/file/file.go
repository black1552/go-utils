// Package file 提供文件与目录操作工具。
package file

import (
	"fmt"
	"github.com/black1552/go-utils/container/array"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/black1552/go-utils/log"
	"github.com/gogf/gf/v2/container/gtype"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/olekukonko/errors"
)

const (
	// Separator 文件系统路径分隔符。
	// 这里将分隔符定义为变量，
	// 以便开发者在必要时可以对其修改。
	Separator = string(filepath.Separator)

	// DefaultPermOpen 是打开文件时的默认权限。
	DefaultPermOpen = os.FileMode(0666)

	// DefaultPermCopy 是复制文件/目录时的默认权限。
	DefaultPermCopy = os.FileMode(0755)
)

var (
	// main 包的绝对文件路径。
	// 它只能被检查和设置一次。
	mainPkgPath = gtype.NewString()

	// selfPath 是当前运行的可执行文件路径。
	// 由于它被使用得最频繁，因此被定义为包内部变量。
	selfPath = ""
)

// 初始化时记录当前可执行文件路径，使 SelfPath/SelfName/SelfDir 可用。
func init() {
	if path, err := os.Executable(); err == nil {
		selfPath = path
	}
}

// Mkdir 按给定路径 `path` 递归创建目录。
// 建议参数 `path` 使用绝对路径，而不是相对路径。
//
// 示例：
//
//	err := file.Mkdir("data/logs") // err 为 nil 表示创建成功
func Mkdir(path string) (err error) {
	if err = os.MkdirAll(path, os.ModePerm); err != nil {
		err = errors.Wrapf(err, `os.MkdirAll 为路径 "%s" 创建目录失败，权限为 "%d"`, path, os.ModePerm)
		return err
	}
	return nil
}

// Create 按给定路径 `path` 递归创建文件。
// 建议参数 `path` 使用绝对路径。
//
// 示例：
//
//	file, err := file.Create("data/app.log") // 目录不存在时自动创建
//	_ = file.Close()
func Create(path string) (*os.File, error) {
	dir := Dir(path)
	if !Exists(dir) {
		if err := Mkdir(dir); err != nil {
			return nil, err
		}
	}
	file, err := os.Create(path)
	if err != nil {
		err = errors.Wrapf(err, `os.Create 创建文件 "%s" 失败`, path)
	}
	return file, err
}

// Open 以只读方式打开文件/目录。
//
// 示例：
//
//	file, err := file.Open("data/app.log") // 以只读方式打开
//	_ = file.Close()
func Open(path string) (*os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		err = errors.Wrapf(err, `os.Open 打开 "%s" 失败`, path)
	}
	return file, err
}

// OpenFile 使用自定义的 `flag` 和 `perm` 打开文件/目录。
// 参数 `flag` 形如：O_RDONLY、O_RDWR、O_RDWR|O_CREATE|O_TRUNC 等。
//
// 示例：
//
//	file, err := file.OpenFile("data/app.log", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
//	_ = file.Close()
func OpenFile(path string, flag int, perm os.FileMode) (*os.File, error) {
	file, err := os.OpenFile(path, flag, perm)
	if err != nil {
		err = errors.Wrapf(err, `os.OpenFile 打开 "%s" 失败，flag 为 "%d"，perm 为 "%d"`, path, flag, perm)
	}
	return file, err
}

// OpenWithFlag 使用默认权限和自定义的 `flag` 打开文件/目录。
// 默认 `perm` 为 0666。
// 参数 `flag` 形如：O_RDONLY、O_RDWR、O_RDWR|O_CREATE|O_TRUNC 等。
//
// 示例：
//
//	file, err := file.OpenWithFlag("data/app.log", os.O_WRONLY|os.O_APPEND)
//	_ = file.Close()
func OpenWithFlag(path string, flag int) (*os.File, error) {
	file, err := OpenFile(path, flag, DefaultPermOpen)
	if err != nil {
		return nil, err
	}
	return file, nil
}

// OpenWithFlagPerm 使用自定义的 `flag` 和 `perm` 打开文件/目录。
// 参数 `flag` 形如：O_RDONLY、O_RDWR、O_RDWR|O_CREATE|O_TRUNC 等。
// 参数 `perm` 形如：0600、0666、0777 等。
//
// 示例：
//
//	file, err := file.OpenWithFlagPerm("data/secret.txt", os.O_WRONLY|os.O_CREATE, 0600)
//	_ = file.Close()
func OpenWithFlagPerm(path string, flag int, perm os.FileMode) (*os.File, error) {
	file, err := OpenFile(path, flag, perm)
	if err != nil {
		return nil, err
	}
	return file, nil
}

// Join 使用当前系统的文件分隔符连接字符串数组中的多个路径。
//
// 示例：
//
//	p := file.Join("data", "logs", "app.log") // 形如 "data/logs/app.log"，分隔符随系统
func Join(paths ...string) string {
	var s string
	for _, path := range paths {
		if s != "" {
			s += Separator
		}
		s += strings.TrimRight(path, Separator)
	}
	return s
}

// Exists 检查给定的 `path` 是否存在。
//
// 示例：
//
//	ok := file.Exists("data/config.yaml") // true 表示存在
func Exists(path string) bool {
	if stat, err := os.Stat(path); stat != nil && !os.IsNotExist(err) {
		return true
	}
	return false
}

// IsDir 检查给定的 `path` 是否为目录。
// 注意，如果 `path` 不存在，则返回 false。
//
// 示例：
//
//	ok := file.IsDir("data") // 存在且为目录时返回 true
func IsDir(path string) bool {
	s, err := os.Stat(path)
	if err != nil {
		return false
	}
	return s.IsDir()
}

// Pwd 返回当前工作目录的绝对路径。
// 注意，如果获取当前工作目录失败，则返回空字符串。
//
// 示例：
//
//	dir := file.Pwd() // 当前工作目录的绝对路径
func Pwd() string {
	path, err := os.Getwd()
	if err != nil {
		return ""
	}
	return path
}

// Chdir 将当前工作目录更改为指定的目录。
// 如果发生错误，它将是 *PathError 类型。
//
// 示例：
//
//	err := file.Chdir("data") // 将当前工作目录切换到 data
func Chdir(dir string) (err error) {
	err = os.Chdir(dir)
	if err != nil {
		err = errors.Wrapf(err, `os.Chdir 切换到目录 "%s" 失败`, dir)
	}
	return
}

// IsFile 检查给定的 `path` 是否是文件，这意味着它不是目录。
// 请注意，如果 `path` 不存在，它会返回 false。
//
// 示例：
//
//	ok := file.IsFile("config.yaml") // 存在且不是目录时返回 true
func IsFile(path string) bool {
	s, err := Stat(path)
	if err != nil {
		return false
	}
	return !s.IsDir()
}

// Stat 返回描述指定文件的 FileInfo。
// 如果发生错误，它将是 *PathError 类型。
//
// 示例：
//
//	info, err := file.Stat("config.yaml")
//	modTime := info.ModTime() // 文件最后修改时间（time.Time）
func Stat(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		err = errors.Wrapf(err, `os.Stat 获取文件 "%s" 信息失败`, path)
	}
	return info, err
}

// Move 将 `src` 重命名（移动）到 `dst` 路径。
// 如果 `dst` 已存在且不是目录，它将被替换。
//
// 示例：
//
//	err := file.Move("data/app.log", "data/app.log.bak") // 重命名或移动，目标存在时被替换
func Move(src string, dst string) (err error) {
	err = os.Rename(src, dst)
	if err != nil {
		err = errors.Wrapf(err, `os.Rename 从 "%s" 到 "%s" 失败`, src, dst)
	}
	return
}

// Rename 是 Move 的别名。
// 参见 Move。
//
// 示例：
//
//	err := file.Rename("config.yaml", "config.bak.yaml") // 等价于 file.Move
func Rename(src string, dst string) error {
	return Move(src, dst)
}

// DirNames 返回给定目录 `path` 的子文件名。
// 注意返回的名称不是绝对路径。
//
// 示例：
//
//	names, err := file.DirNames("data") // 仅名称，如 []string{"app.log", "config.yaml"}
func DirNames(path string) ([]string, error) {
	f, err := Open(path)
	if err != nil {
		return nil, err
	}
	list, err := f.Readdirnames(-1)
	_ = f.Close()
	if err != nil {
		err = errors.Wrapf(err, `读取目录文件失败，路径为“%s”`, path)
		return nil, err
	}
	return list, nil
}

// Glob 返回所有匹配模式的文件名，如果没有匹配的文件则返回 nil。
// 模式的语法与 Match 中的相同。
// 模式可以描述分层名称，例如 /usr/*/bin/ed（假设分隔符是 '/'）。
//
// Glob 会忽略文件系统错误，例如读取目录时的 I/O 错误。唯一可能返回的错误是 ErrBadPattern，当模式格式错误时返回。
//
// 示例：
//
//	list, err := file.Glob("data/*.log")         // 返回匹配的完整路径
//	names, err := file.Glob("data/*.log", true)  // 仅返回文件名
func Glob(pattern string, onlyNames ...bool) ([]string, error) {
	list, err := filepath.Glob(pattern)
	if err != nil {
		err = errors.Wrapf(err, `filepath.Glob 失败，模式为“%s”`, pattern)
		return nil, err
	}
	if len(onlyNames) > 0 && onlyNames[0] && len(list) > 0 {
		array := make([]string, len(list))
		for k, v := range list {
			array[k] = Basename(v)
		}
		return array, nil
	}
	return list, nil
}

// RemoveFile 删除指定的文件或（空）目录。
//
// 示例：
//
//	err := file.RemoveFile("data/app.log") // 删除单个文件或空目录
func RemoveFile(path string) (err error) {
	if err = os.Remove(path); err != nil {
		err = errors.Wrapf(err, `os.Remove 删除路径 "%s" 失败`, path)
	}
	return
}

// RemoveAll 删除路径及其包含的任何子项。
// 它会删除它能删除的所有内容，但会返回它遇到的第一个错误。
// 如果路径不存在，RemoveAll
// 返回 nil（没有错误）。
//
// 示例：
//
//	err := file.RemoveAll("data/cache") // 递归删除目录及其内容
func RemoveAll(path string) (err error) {
	if err = os.RemoveAll(path); err != nil {
		err = errors.Wrapf(err, `os.RemoveAll 处理路径 "%s" 失败`, path)
	}
	return
}

// IsReadable 检查给定的 `path` 是否可读。
//
// 示例：
//
//	ok := file.IsReadable("config.yaml") // 可读时返回 true
func IsReadable(path string) bool {
	result := true
	file, err := os.OpenFile(path, os.O_RDONLY, DefaultPermOpen)
	if err != nil {
		result = false
	}
	if file != nil {
		_ = file.Close()
	}
	return result
}

// IsWritable 检查给定的 `path` 是否可写。
//
// TODO 提高性能；使用 golang.org/x/sys 实现跨平台
//
// 示例：
//
//	ok := file.IsWritable("data") // 目录可写时返回 true
func IsWritable(path string) bool {
	result := true
	if IsDir(path) {
		// 如果它是一个目录，创建一个临时文件以测试它是否可写。
		tmpFile := strings.TrimRight(path, Separator) + Separator + gconv.String(time.Now().UnixNano())
		if f, err := Create(tmpFile); err != nil || !Exists(tmpFile) {
			result = false
		} else {
			_ = f.Close()
			_ = RemoveFile(tmpFile)
		}
	} else {
		// 如果它是一个文件，检查是否可以打开它。
		file, err := os.OpenFile(path, os.O_WRONLY, DefaultPermOpen)
		if err != nil {
			result = false
		}
		if file != nil {
			_ = file.Close()
		}
	}
	return result
}

// Chmod 是 os.Chmod 的别名。
// 参见 os.Chmod。
//
// 示例：
//
//	err := file.Chmod("bin/app", 0755) // 设置为可执行权限
func Chmod(path string, mode os.FileMode) (err error) {
	err = os.Chmod(path, mode)
	if err != nil {
		err = errors.Wrapf(err, `os.Chmod 失败，路径为“%s”，模式为“%s”`, path, mode)
	}
	return
}

// Abs 返回路径的绝对表示。
// 如果路径不是绝对路径，它将与当前工作目录连接以将其转换为绝对路径。
// 给定文件的绝对路径名称不保证是唯一的。
// Abs 会对结果调用 Clean。
//
// 示例：
//
//	p := file.Abs("data/app.log") // 返回基于当前工作目录的绝对路径
func Abs(path string) string {
	p, _ := filepath.Abs(path)
	return p
}

// RealPath 将给定的 `path` 转换为其绝对路径
// 并检查文件路径是否存在。
// 如果文件不存在，返回空字符串。
//
// 示例：
//
//	p := file.RealPath("config.yaml") // 文件不存在时返回空字符串
func RealPath(path string) string {
	p, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	if !Exists(p) {
		return ""
	}
	return p
}

// SelfPath 返回当前运行进程（可执行文件）的绝对文件路径。
//
// 示例：
//
//	p := file.SelfPath() // 当前可执行文件的绝对路径
func SelfPath() string {
	return selfPath
}

// SelfName 返回当前运行进程（可执行文件）的文件名。
//
// 示例：
//
//	name := file.SelfName() // 如 "app" 或 "app.exe"
func SelfName() string {
	return Basename(SelfPath())
}

// SelfDir 返回当前运行进程（可执行文件）的绝对目录路径。
//
// 示例：
//
//	dir := file.SelfDir() // 可执行文件所在目录的绝对路径
func SelfDir() string {
	return filepath.Dir(SelfPath())
}

// Basename 返回路径的最后一个元素，该元素包含文件扩展名。
// 在提取最后一个元素之前会移除尾部的路径分隔符。
// 如果路径为空，Base 会返回“.”。
// 如果路径完全由分隔符组成，Basename 会返回单个分隔符。
//
// 示例：
//
//	file.Basename("/var/www/file.js") // "file.js"
//	file.Basename("file.js")          // "file.js"
func Basename(path string) string {
	return filepath.Base(path)
}

// Name 返回路径的最后一个元素，不包含文件扩展名。
//
// 示例：
//
//	file.Name("/var/www/file.js") // "file"
//	file.Name("file.js")          // "file"
func Name(path string) string {
	base := filepath.Base(path)
	if i := strings.LastIndexByte(base, '.'); i != -1 {
		return base[:i]
	}
	return base
}

// Dir 返回路径中除最后一个元素之外的所有部分，通常是路径的目录。
// 在去掉最后一个元素后，Dir 会对路径调用 Clean，并移除尾部的斜杠。
// 如果 `path` 为空，Dir 返回“.”。
// 如果 `path` 为“.”，Dir 将路径视为当前工作目录。
// 如果 `path` 完全由分隔符组成，Dir 返回单个分隔符。
// 返回的路径不会以分隔符结尾，除非它是根目录。
//
// 示例：
//
//	file.Dir("/var/www/file.js") // "/var/www"
//	file.Dir("file.js")          // "."
//	file.Dir("data/app.log")     // "data"
func Dir(path string) string {
	if path == "." {
		return filepath.Dir(RealPath(path))
	}
	return filepath.Dir(path)
}

// IsEmpty 检查给定的 `path` 是否为空。
// 如果 `path` 是文件夹，它会检查下面是否有任何文件。
// 如果 `path` 是文件，它会检查文件大小是否为零。
// 注意，如果 `path` 不存在，它会返回 true。
//
// 示例：
//
//	ok := file.IsEmpty("data/logs") // 目录为空或文件大小为 0 时返回 true
func IsEmpty(path string) bool {
	stat, err := Stat(path)
	if err != nil {
		return true
	}
	if stat.IsDir() {
		file, err := os.Open(path)
		if err != nil {
			return true
		}
		if file == nil {
			return true
		}
		defer func(file *os.File) {
			err := file.Close()
			if err != nil {
				log.Errorf("file.Close 关闭文件失败: %v", err)
			}
		}(file)
		names, err := file.Readdirnames(-1)
		if err != nil {
			return true
		}
		return len(names) == 0
	}
	return stat.Size() == 0
}

// Ext 返回路径使用的文件名扩展名。
// 扩展名是在路径的最后一个元素中从最后一个点开始的后缀；如果没有点，则为空。
// 注意：结果包含符号“.”。
//
// 示例：
//
//	file.Ext("main.go")  // ".go"
//	file.Ext("api.json") // ".json"
func Ext(path string) string {
	ext := filepath.Ext(path)
	if p := strings.IndexByte(ext, '?'); p != -1 {
		ext = ext[0:p]
	}
	return ext
}

// ExtName 类似于函数 Ext，它返回路径使用的文件名扩展名，
// 但结果不包含符号 '.'。
//
// 示例：
//
//	file.ExtName("main.go")  // "go"
//	file.ExtName("api.json") // "json"
func ExtName(path string) string {
	return strings.TrimLeft(Ext(path), ".")
}

// Temp 检索并返回当前系统的临时目录。
//
// 可选参数 `names` 指定子文件夹/子文件，
// 它们将与当前系统分隔符合并，并与路径一起返回。
//
// 示例：
//
//	dir := file.Temp()                        // 当前系统的临时目录
//	file := file.Temp("go-utils", "app.log")  // 临时目录下的子路径
func Temp(names ...string) string {
	path := os.TempDir()
	for _, name := range names {
		path = Join(path, name)
	}
	return path
}

// GetResourceAllPath 读取指定目录下的文件名，
// 并返回对应的静态资源访问路径列表。
//
// 示例：
//
//	paths := file.GetResourceAllPath("images") // 形如 []string{"/static/images/logo.png"}
func GetResourceAllPath(path string) []string {
	if path == "" {
		path = "/"
	}
	basePath, _ := os.Getwd()
	filePath := filepath.Join(basePath, "resource")
	if path != "/" {
		filePath += filepath.Join(filePath, path)
	}
	f, err := os.Open(path)
	if err != nil {
		log.Error("打开文件失败：", err)
		panic(err)
	}
	paths, err := f.Readdirnames(-1)
	_ = f.Close()
	if err != nil {
		log.Error("读取文件目录失败：", err)
		panic(err)
	}
	// 文件名包含扩展名时视为静态资源，拼接为静态访问路径；否则原样返回。
	return array.Map(paths, func(name string) string {
		if !strings.Contains(name, ".") {
			return name
		}
		if path == "/" {
			return "/static/" + name
		}
		return "/static/" + path + "/" + name
	})
}

// ReadFile 读取指定文件的全部内容。
//
// 示例：
//
//	data, err := file.ReadFile("config.yaml")
func ReadFile(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, errors.Wrapf(err, `读取文件 "%s" 失败`, path)
	}
	return data, nil
}

// ReadTextFile 读取指定文件的全部内容并以字符串返回。
//
// 示例：
//
//	text, err := file.ReadTextFile("config.yaml")
func ReadTextFile(path string) (string, error) {
	data, err := ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile 将数据写入指定文件，文件不存在时自动创建（含父目录）。
//
// 示例：
//
//	err := file.WriteFile("data/output.txt", []byte("hello"))
func WriteFile(path string, data []byte) error {
	if dir := Dir(path); dir != "" && !Exists(dir) {
		if err := Mkdir(dir); err != nil {
			return err
		}
	}
	if err := os.WriteFile(path, data, DefaultPermOpen); err != nil {
		return errors.Wrapf(err, `写入文件 "%s" 失败`, path)
	}
	return nil
}

// AppendFile 将数据追加到指定文件末尾，文件或父目录不存在时自动创建。
//
// 示例：
//
//	err := file.AppendFile("logs/app.log", []byte("新的一行\n"))
func AppendFile(path string, data []byte) error {
	if dir := Dir(path); dir != "" && !Exists(dir) {
		if err := Mkdir(dir); err != nil {
			return err
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, DefaultPermOpen)
	if err != nil {
		return errors.Wrapf(err, `打开文件 "%s" 失败`, path)
	}
	defer func() {
		_ = file.Close()
	}()
	if _, err := file.Write(data); err != nil {
		return errors.Wrapf(err, `追加写入文件 "%s" 失败`, path)
	}
	return nil
}

// ReadLines 按行读取文件内容，自动去除行尾的 \r，并忽略末尾空行。
//
// 示例：
//
//	lines, err := file.ReadLines("data/list.txt")
func ReadLines(path string) ([]string, error) {
	content, err := ReadTextFile(path)
	if err != nil {
		return nil, err
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.TrimRight(content, "\n")
	if content == "" {
		return []string{}, nil
	}
	lines := strings.Split(content, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines, nil
}

// Copy 将源文件复制到目标路径，目标文件已存在时会被覆盖。
//
// 示例：
//
//	err := file.Copy("data/a.txt", "backup/a.txt")
func Copy(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return errors.Wrapf(err, `打开源文件 "%s" 失败`, src)
	}
	defer func() {
		_ = source.Close()
	}()
	if dir := Dir(dst); dir != "" && !Exists(dir) {
		if err := Mkdir(dir); err != nil {
			return err
		}
	}
	target, err := os.Create(dst)
	if err != nil {
		return errors.Wrapf(err, `创建目标文件 "%s" 失败`, dst)
	}
	defer func() {
		_ = target.Close()
	}()
	if _, err := io.Copy(target, source); err != nil {
		return errors.Wrapf(err, `复制文件 "%s" 到 "%s" 失败`, src, dst)
	}
	return nil
}

// CopyDir 递归复制目录，目标目录不存在时自动创建；目标目录已存在时合并内容。
//
// 示例：
//
//	err := file.CopyDir("assets", "backup/assets")
func CopyDir(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return errors.Wrapf(err, `读取源目录 "%s" 失败`, src)
	}
	if !info.IsDir() {
		return fmt.Errorf("源路径 %q 不是目录", src)
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relative)
		if info.IsDir() {
			return Mkdir(target)
		}
		return Copy(path, target)
	})
}
