// Package properties 提供基于 Go 标准库的 properties 配置解析与序列化能力。
//
// 本包不依赖任何第三方库，仅使用 fmt、os、sort 与 strings，支持：
//   - 键值：key=value 或 key: value 两种分隔符，键与值的首尾空白都会被去除；
//   - 注释：# 与 ! 开头的整行注释，以及空行。
//
// 解析采用“后者覆盖”策略：重复键后出现的值覆盖先出现的值。注释只支持整行
// 形式，值中的 # 或 ! 不会被当作注释起始符。非法行（既不是注释、空行，
// 也没有 = 或 : 分隔符）会返回带行号的中文错误。
//
// Encode 按 key 字典序升序输出 key=value，每个键值对占一行并以 \n 结尾，
// 输出结果可被 Parse 再次解析，从而支持往返转换。
package properties

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// Parse 解析 properties 文本并返回键值映射。
//
// 支持的语法为 key=value、key: value、# 与 ! 整行注释以及空行；键和值两侧的
// 空白会被去除，重复键以后者为准。行号从 1 开始计数，遇到非法行时返回
// 形如“第 3 行：……”的中文错误。输入为空或只有注释时返回空映射而非 nil。
//
// 示例：
//
//	m, err := properties.Parse("host=localhost\nport: 8080\n")
//	// err 为 nil，m["host"] 为 "localhost"，m["port"] 为 "8080"
func Parse(content string) (map[string]string, error) {
	values := make(map[string]string)

	lines := strings.Split(content, "\n")
	for idx, raw := range lines {
		lineNo := idx + 1
		line := strings.TrimSpace(raw)
		if lineNo == 1 {
			// 去除可能存在的 UTF-8 BOM，避免首个键名被污染。
			line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		}
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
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
		// 重复键直接覆盖，保持“后者优先”的语义。
		values[key] = value
	}

	return values, nil
}

// Load 读取指定路径的 properties 文件并解析为键值映射。
//
// 文件不存在、无读取权限等 I/O 错误与内容解析错误都会以中文错误返回，
// 解析错误会保留原始行号信息。
//
// 示例：
//
//	m, err := properties.Load("app.properties") // 读取并解析 app.properties
func Load(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 properties 文件 %q 失败：%w", path, err)
	}
	values, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("解析 properties 文件 %q 失败：%w", path, err)
	}
	return values, nil
}

// Encode 把键值映射序列化为 properties 文本。
//
// 键按字典序升序输出，每行格式为 key=value 并以 \n 结尾；空映射返回 ""。
// 键与值均原样写出，因此调用方应避免键或值中包含换行符。
//
// 示例：
//
//	text := properties.Encode(map[string]string{"b": "2", "a": "1"})
//	// text 为 "a=1\nb=2\n"
func Encode(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var b strings.Builder
	for _, key := range keys {
		b.WriteString(key)
		b.WriteString("=")
		b.WriteString(values[key])
		b.WriteString("\n")
	}
	return b.String()
}

// Get 获取指定键的值，键不存在时返回第一个默认值。
//
// 未提供默认值且键不存在时返回 ""；键存在但值为空字符串时返回 ""，
// 不会回退到默认值。
//
// 示例：
//
//	host := properties.Get(m, "host", "localhost") // 键不存在时返回 "localhost"
func Get(values map[string]string, key string, def ...string) string {
	if value, ok := values[key]; ok {
		return value
	}
	if len(def) > 0 {
		return def[0]
	}
	return ""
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
