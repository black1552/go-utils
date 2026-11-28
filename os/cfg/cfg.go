// Package cfg 提供简单的配置加载与点路径取值能力。
//
// 本包只依赖标准库 encoding/json 以及仓库内的 encoding/ini、
// encoding/properties 包，支持 JSON、INI 与 properties 三种配置来源，
// 并把它们统一为以 map[string]any 组织的内存结构：
//   - JSON：嵌套对象保持为 map[string]any，数组保持为 []any，数字保留为 json.Number；
//   - INI：每个节区转换为以节区名为键的子映射，节区内键值保持字符串；
//   - properties：键值平铺在顶层并保持字符串，键本身可以包含点。
//
// 取值使用点路径逐层查找，数组用数字下标表示，例如 "server.port" 与
// "items.0.name"；每一层优先匹配完整的剩余路径作为字面键，因此
// properties 中本身含点的键可以直接按原样取值。类型转换失败时统一返回零值。
//
// 示例：
//
//	cfg, err := cfg.LoadJSON("config.json")
//	if err != nil {
//		log.Fatal(err)
//	}
//	port := cfg.GetInt("server.port")      // 读取 JSON 中的嵌套端口
//	name := cfg.GetString("items.0.name") // 读取数组第一个元素的 name
package cfg

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/black1552/go-utils/encoding/ini"
	"github.com/black1552/go-utils/encoding/properties"
)

// Config 表示一份已加载的配置，内部以顶层键值映射保存数据。
//
// JSON 对象的嵌套结构保持为 map[string]any 与 []any，因此可以使用
// “server.port”“items.0.name”形式的点路径逐层取值；INI 的节区会转换为
// 以节区名为键的子映射，properties 则以原始键值平铺在顶层。
// 零值 Config 不可直接使用，请通过 New 或各 Load 函数创建。
//
// 示例：
//
//	cfg, err := cfg.LoadINI("config.ini")
//	if err != nil {
//		log.Fatal(err)
//	}
//	host := cfg.Get("server.host")
type Config struct {
	// data 保存顶层配置，值为嵌套对象、数组或标量。
	data map[string]any
}

// New 创建一个空配置，对其做任何点路径取值都会得到零值。
//
// 示例：
//
//	cfg := cfg.New()
//	values := cfg.All() // values 为空映射，且不是 nil
func New() *Config {
	return &Config{data: make(map[string]any)}
}

// LoadJSON 读取指定路径的 JSON 文件并解析为 Config。
//
// 文件内容交由 LoadJSONBytes 解析，因此同样要求顶层为 JSON 对象，
// 数字保留为 json.Number。文件不存在、读取失败或内容非法都会返回中文错误。
//
// 示例：
//
//	cfg, err := cfg.LoadJSON("config.json") // 读取并解析当前目录下的 config.json
//	// err 为 nil 时，cfg.GetInt("server.port") 可取得嵌套的端口值
func LoadJSON(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取 JSON 文件 %q 失败：%w", path, err)
	}
	cfg, err := LoadJSONBytes(data)
	if err != nil {
		return nil, fmt.Errorf("解析 JSON 文件 %q 失败：%w", path, err)
	}
	return cfg, nil
}

// LoadJSONBytes 解析 JSON 字节并返回 Config。
//
// 解析使用 json.Decoder 并开启 UseNumber，数字会保留为 json.Number，
// 避免大整数被浮点化。顶层必须是 JSON 对象；内容为空、语法非法、存在
// 多余内容或顶层不是对象时都会返回中文错误。
//
// 示例：
//
//	cfg, err := cfg.LoadJSONBytes([]byte(`{"server":{"port":8080}}`))
//	// err 为 nil 时，cfg.GetInt("server.port") 返回 8080
func LoadJSONBytes(data []byte) (*Config, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var raw any
	if err := decoder.Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("解析 JSON 失败：内容为空")
		}
		return nil, fmt.Errorf("解析 JSON 失败：%w", err)
	}

	var extra any
	switch err := decoder.Decode(&extra); {
	case err == io.EOF:
	case err != nil:
		return nil, fmt.Errorf("解析 JSON 失败：尾部存在非法内容：%w", err)
	default:
		return nil, errors.New("解析 JSON 失败：存在多余内容")
	}

	values, ok := raw.(map[string]any)
	if !ok {
		return nil, errors.New("解析 JSON 失败：顶层必须是 JSON 对象")
	}
	return &Config{data: values}, nil
}

// LoadINI 基于 encoding/ini 读取并解析 INI 文件。
//
// 每个节区转换为以节区名为键的 map[string]any 子映射，节区内的键值保持
// 字符串类型，因此点路径写作 "section.key"，例如 "server.host"。
// 第一个节区之前的根键值放在顶层；若根键名与节区名相同，以节区为准。
// 读取失败或内容解析失败都会返回中文错误。
//
// 示例：
//
//	cfg, err := cfg.LoadINI("config.ini")
//	// err 为 nil 时，cfg.Get("server.host") 返回节区 server 的 host 键
func LoadINI(path string) (*Config, error) {
	ini, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("加载 INI 配置失败：%w", err)
	}

	values := make(map[string]any)
	for key, value := range ini.Section("") {
		values[key] = value
	}
	for _, name := range ini.Sections() {
		section := make(map[string]any)
		for key, value := range ini.Section(name) {
			section[key] = value
		}
		values[name] = section
	}
	return &Config{data: values}, nil
}

// LoadProperties 基于 encoding/properties 读取并解析 properties 文件。
//
// 所有键值平铺在顶层并保持字符串类型，键本身可以包含点，例如 "app.name"。
// 取值时会优先匹配完整路径的字面键，因此含点的键无需额外转义即可读取。
// 读取失败或内容解析失败都会返回中文错误。
//
// 示例：
//
//	cfg, err := cfg.LoadProperties("app.properties")
//	// err 为 nil 时，cfg.GetString("app.name") 返回 app.name 对应的值
func LoadProperties(path string) (*Config, error) {
	values, err := properties.Load(path)
	if err != nil {
		return nil, fmt.Errorf("加载 properties 配置失败：%w", err)
	}

	data := make(map[string]any, len(values))
	for key, value := range values {
		data[key] = value
	}
	return &Config{data: data}, nil
}

// Get 按点路径返回配置值，路径不存在时返回 nil。
//
// 路径以点号分段，逐层在 map[string]any 中查找；JSON 数组用数字下标表示，
// 例如 "items.0.name"。每一层都会优先把完整的剩余路径当作字面键匹配，
// 因此 properties 中含点的键（如 "app.name"）可以直接取值。空路径、
// nil 接收者以及路径中间出现非容器值时都返回 nil。
//
// 示例：
//
//	cfg, _ := cfg.LoadJSONBytes([]byte(`{"server":{"host":"localhost"}}`))
//	host := cfg.Get("server.host") // 返回 "localhost"
func (c *Config) Get(path string) any {
	if c == nil || c.data == nil || path == "" {
		return nil
	}
	return lookup(c.data, path)
}

// GetString 按点路径返回字符串值，无法转换时返回空字符串。
//
// 字符串原样返回；json.Number 返回其原始文本；bool 返回 "true" 或 "false"；
// 整数与浮点数转换为十进制文本；嵌套对象、数组、nil 等其它值返回 ""。
//
// 示例：
//
//	cfg, _ := cfg.LoadJSONBytes([]byte(`{"server":{"port":8080}}`))
//	port := cfg.GetString("server.port") // 数字 8080 返回 "8080"
func (c *Config) GetString(path string) string {
	switch value := c.Get(path).(type) {
	case string:
		return value
	case json.Number:
		return value.String()
	case bool:
		return strconv.FormatBool(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(value), 'f', -1, 32)
	case int:
		return strconv.Itoa(value)
	case int8:
		return strconv.FormatInt(int64(value), 10)
	case int16:
		return strconv.FormatInt(int64(value), 10)
	case int32:
		return strconv.FormatInt(int64(value), 10)
	case int64:
		return strconv.FormatInt(value, 10)
	case uint:
		return strconv.FormatUint(uint64(value), 10)
	case uint8:
		return strconv.FormatUint(uint64(value), 10)
	case uint16:
		return strconv.FormatUint(uint64(value), 10)
	case uint32:
		return strconv.FormatUint(uint64(value), 10)
	case uint64:
		return strconv.FormatUint(value, 10)
	default:
		return ""
	}
}

// GetInt 按点路径返回整数值，无法转换时返回 0。
//
// 整数类型直接返回；浮点数截断取整；json.Number 先按整数解析，失败再按
// 浮点数处理；字符串使用 strconv.Atoi 解析并忽略首尾空白；bool 为 true 时
// 返回 1、false 时返回 0。解析失败与类型不匹配都返回 0。
//
// 示例：
//
//	cfg, _ := cfg.LoadJSONBytes([]byte(`{"server":{"port":8080}}`))
//	port := cfg.GetInt("server.port") // 返回 8080
func (c *Config) GetInt(path string) int {
	switch value := c.Get(path).(type) {
	case int:
		return value
	case int8:
		return int(value)
	case int16:
		return int(value)
	case int32:
		return int(value)
	case int64:
		return int(value)
	case uint:
		return int(value)
	case uint8:
		return int(value)
	case uint16:
		return int(value)
	case uint32:
		return int(value)
	case uint64:
		return int(value)
	case float64:
		return int(value)
	case float32:
		return int(value)
	case json.Number:
		if n, err := value.Int64(); err == nil {
			return int(n)
		}
		if f, err := value.Float64(); err == nil {
			return int(f)
		}
		return 0
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0
		}
		return n
	case bool:
		if value {
			return 1
		}
		return 0
	default:
		return 0
	}
}

// GetBool 按点路径返回布尔值，无法转换时返回 false。
//
// bool 直接返回；字符串使用 strconv.ParseBool 解析，接受 "1"、"0"、
// "true"、"false"、"t"、"f" 等写法（大小写变体同样有效）；数字类型非零为
// true、零为 false。解析失败与类型不匹配都返回 false。
//
// 示例：
//
//	cfg, _ := cfg.LoadJSONBytes([]byte(`{"server":{"debug":true}}`))
//	debug := cfg.GetBool("server.debug") // 返回 true
func (c *Config) GetBool(path string) bool {
	switch value := c.Get(path).(type) {
	case bool:
		return value
	case string:
		result, err := strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return false
		}
		return result
	case json.Number:
		if n, err := value.Int64(); err == nil {
			return n != 0
		}
		if f, err := value.Float64(); err == nil {
			return f != 0
		}
		return false
	case float64:
		return value != 0
	case float32:
		return value != 0
	case int:
		return value != 0
	case int8:
		return value != 0
	case int16:
		return value != 0
	case int32:
		return value != 0
	case int64:
		return value != 0
	case uint:
		return value != 0
	case uint8:
		return value != 0
	case uint16:
		return value != 0
	case uint32:
		return value != 0
	case uint64:
		return value != 0
	default:
		return false
	}
}

// All 返回顶层配置的浅拷贝，修改返回值的顶层条目不会影响 Config。
//
// 嵌套的 map 与切片仍与原配置共享，需要深层修改时应自行复制。
// nil 接收者返回空映射而非 nil。
//
// 示例：
//
//	cfg, _ := cfg.LoadJSONBytes([]byte(`{"server":{"port":8080}}`))
//	all := cfg.All()       // all 是顶层副本
//	delete(all, "server")  // 不会影响 cfg 内部的配置
func (c *Config) All() map[string]any {
	result := make(map[string]any)
	if c == nil {
		return result
	}
	for key, value := range c.data {
		result[key] = value
	}
	return result
}

// lookup 从 node 出发按点路径取值，路径不存在或类型不匹配时返回 nil。
//
// 对映射节点会先尝试把整段剩余路径当作字面键，再按第一个点分段下钻，
// 从而兼顾 properties 中含点的键与常规嵌套路径；对切片节点则把首段
// 解析为数字下标。
func lookup(node any, path string) any {
	if path == "" {
		return nil
	}
	head, rest, hasRest := strings.Cut(path, ".")

	switch current := node.(type) {
	case map[string]any:
		if value, ok := current[path]; ok {
			return value
		}
		value, ok := current[head]
		if !ok {
			return nil
		}
		if !hasRest {
			return value
		}
		return lookup(value, rest)
	case []any:
		index, err := strconv.Atoi(head)
		if err != nil || index < 0 || index >= len(current) {
			return nil
		}
		if !hasRest {
			return current[index]
		}
		return lookup(current[index], rest)
	default:
		return nil
	}
}
