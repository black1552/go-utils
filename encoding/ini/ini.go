// Package ini 提供基于 Go 标准库的 INI 配置文件解析与序列化能力。
//
// 本包不依赖任何第三方库，仅使用 fmt、os、sort 与 strings，支持：
//   - 节区：[section] 形式的节区标题，节区名首尾空白会被去除；
//   - 键值：key=value 或 key: value 两种分隔符，键与值的首尾空白都会被去除；
//   - 注释：# 与 ; 开头的整行注释，以及空行；
//   - 根键值：出现在第一个节区之前的键值，归属于空节区名 ""。
//
// 解析采用“后者覆盖”策略：同一节区下的重复键，后出现的值覆盖先出现的值；
// 重复出现的同名节区会合并到同一个节区中。注释只支持整行形式，
// 值中的 # 或 ; 不会被当作注释起始符，因此值可以原样包含这些字符。
//
// 非法行（既不是注释、空行、节区，也没有 = 或 : 分隔符）会返回带行号的
// 中文错误，便于定位配置文件的问题。
package ini

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Ini 表示一份已解析的 INI 配置。
//
// 内部按“节区名 -> 键 -> 值”的两级映射保存数据，根键值放在键为 "" 的节区中。
// 零值 Ini 不可直接使用，请通过 Parse 或 Load 创建。
type Ini struct {
	// data 保存全部配置，外层键为节区名，根键值的节区名为空字符串。
	data map[string]map[string]string
}

// Parse 解析 INI 文本并返回 Ini 实例。
//
// 支持的语法为 [section] 节区、key=value、key: value、# 与 ; 整行注释以及空行；
// 键和值两侧的空白会被去除，重复键以后者为准。行号从 1 开始计数，
// 遇到非法行时返回形如“第 3 行：……”的中文错误。
//
// 示例：
//
//	ini, err := ini.Parse("[server]\nhost = localhost\nport: 8080\n")
//	// err 为 nil，ini.Get("server", "host") 返回 "localhost"
func Parse(content string) (*Ini, error) {
	ini := &Ini{data: make(map[string]map[string]string)}
	section := ""

	lines := strings.Split(content, "\n")
	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(raw)
		if lineNo == 1 {
			// 去除可能存在的 UTF-8 BOM，避免首个键名被污染。
			line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		}
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("第 %d 行：节区格式非法 %q，缺少结尾的 ]", lineNo, line)
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			if name == "" {
				return nil, fmt.Errorf("第 %d 行：节区名不能为空", lineNo)
			}
			if _, ok := ini.data[name]; !ok {
				ini.data[name] = make(map[string]string)
			}
			section = name
			continue
		}

		sep := separatorIndex(line)
		if sep < 0 {
			return nil, fmt.Errorf("第 %d 行：非法配置行 %q，缺少 = 或 : 分隔符", lineNo, line)
		}
		key := strings.TrimSpace(line[:sep])
		value := strings.TrimSpace(line[sep+1:])
		if key == "" {
			return nil, fmt.Errorf("第 %d 行：键名不能为空", lineNo)
		}
		if _, ok := ini.data[section]; !ok {
			ini.data[section] = make(map[string]string)
		}
		// 重复键直接覆盖，保持“后者优先”的语义。
		ini.data[section][key] = value
	}

	return ini, nil
}

// Load 读取指定路径的 INI 文件并解析为 Ini 实例。
//
// 文件不存在、无读取权限等 I/O 错误与内容解析错误都会以中文错误返回，
// 解析错误会保留原始行号信息。
//
// 示例：
//
//	ini, err := ini.Load("config.ini") // 读取并解析当前目录下的 config.ini
func Load(path string) (*Ini, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 INI 文件 %q 失败：%w", path, err)
	}
	ini, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("解析 INI 文件 %q 失败：%w", path, err)
	}
	return ini, nil
}

// Get 获取指定节区下某个键的值，键不存在时返回第一个默认值。
//
// section 为空字符串时表示无节区的根键值；未提供默认值且键不存在时返回 ""。
// 键存在但值为空字符串时返回 ""，不会回退到默认值。
//
// 示例：
//
//	host := ini.Get("server", "host")              // 键存在时返回其值
//	timeout := ini.Get("server", "timeout", "30s") // 键不存在时返回 "30s"
func (i *Ini) Get(section, key string, def ...string) string {
	if i != nil {
		if values, ok := i.data[section]; ok {
			if value, ok := values[key]; ok {
				return value
			}
		}
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
}

// Section 返回指定节区全部键值对的副本，修改副本不会影响 Ini 内部数据。
//
// section 为空字符串时返回根键值；节区不存在时返回空映射而非 nil。
//
// 示例：
//
//	values := ini.Section("server") // values 是副本，修改它不影响 ini
func (i *Ini) Section(section string) map[string]string {
	result := make(map[string]string)
	if i == nil {
		return result
	}
	for key, value := range i.data[section] {
		result[key] = value
	}
	return result
}

// Sections 返回所有节区名，并按字典序升序排列，不包含根节区 ""。
//
// 示例：
//
//	names := ini.Sections() // 例如 []string{"database", "server"}
func (i *Ini) Sections() []string {
	if i == nil {
		return nil
	}
	names := make([]string, 0, len(i.data))
	for name := range i.data {
		if name == "" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// String 将配置重新序列化为 INI 文本。
//
// 根键值优先输出，随后按节区名升序输出各节区，节区之间以空行分隔；
// 每个节区内的键按字典序升序输出，格式为 key=value，每行以 \n 结尾。
// 空配置返回 ""。序列化结果可被 Parse 再次解析。
//
// 示例：
//
//	text := ini.String() // text 为重新生成的 INI 文本
func (i *Ini) String() string {
	if i == nil {
		return ""
	}
	var b strings.Builder
	if root := i.data[""]; len(root) > 0 {
		writeValues(&b, root)
	}
	for _, name := range i.Sections() {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString("[")
		b.WriteString(name)
		b.WriteString("]\n")
		writeValues(&b, i.data[name])
	}
	return b.String()
}

// separatorIndex 返回行内最早出现的 = 或 : 的下标，都不存在时返回 -1。
func separatorIndex(line string) int {
	eq := strings.IndexByte(line, '=')
	colon := strings.IndexByte(line, ':')
	switch {
	case eq < 0:
		return colon
	case colon < 0:
		return eq
	case eq < colon:
		return eq
	default:
		return colon
	}
}

// writeValues 按 key 字典序把键值对写入 b，每行格式为 key=value\n。
func writeValues(b *strings.Builder, values map[string]string) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		b.WriteString(key)
		b.WriteString("=")
		b.WriteString(values[key])
		b.WriteString("\n")
	}
}
