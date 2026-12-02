// Package redis 提供仅依赖 Go 标准库的 Redis 客户端，对应 GoFrame 的 gredis 组件。
//
// 当前实现包括配置管理、RESP2/RESP3 协议、连接池、Do/Conn/Close、发布订阅、
// 全部命令组、集群槽位路由（MOVED/ASK、SlaveOnly 只读路由）、哨兵主节点
// 发现，以及 gredis 风格的适配器接口。
//
// 示例：
//
//	client, err := redis.New(&redis.Config{Address: "127.0.0.1:6379"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close(context.Background())
//
//	reply, err := client.Do(context.Background(), "PING")
//	fmt.Println(reply.String()) // PONG
package redis

import (
	"crypto/tls"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/black1552/go-utils/util/conv"
)

// Config 是 Redis 客户端配置，字段与 GoFrame gredis.Config 保持一致。
type Config struct {
	Address         string        `json:"address"`         // 支持多个地址，用逗号分隔
	Db              int           `json:"db"`              // Redis 数据库编号
	User            string        `json:"user"`            // AUTH 用户名
	Pass            string        `json:"pass"`            // AUTH 密码
	SentinelUser    string        `json:"sentinel_user"`   // 哨兵 AUTH 用户名
	SentinelPass    string        `json:"sentinel_pass"`   // 哨兵 AUTH 密码
	MinIdle         int           `json:"minIdle"`         // 最小空闲连接数
	MaxIdle         int           `json:"maxIdle"`         // 最大空闲连接数
	MaxActive       int           `json:"maxActive"`       // 最大连接数，0 表示无限制
	MaxConnLifetime time.Duration `json:"maxConnLifetime"` // 连接最大存活时间
	IdleTimeout     time.Duration `json:"idleTimeout"`     // 连接最大空闲时间
	WaitTimeout     time.Duration `json:"waitTimeout"`     // 从连接池获取连接的最长等待时间
	DialTimeout     time.Duration `json:"dialTimeout"`     // TCP 连接超时
	ReadTimeout     time.Duration `json:"readTimeout"`     // TCP 读超时
	WriteTimeout    time.Duration `json:"writeTimeout"`    // TCP 写超时
	MasterName      string        `json:"masterName"`      // 哨兵模式下的主节点名称
	TLS             bool          `json:"tls"`             // 是否使用 TLS
	TLSSkipVerify   bool          `json:"tlsSkipVerify"`   // TLS 是否跳过证书校验
	TLSConfig       *tls.Config   `json:"-"`               // 自定义 TLS 配置
	SlaveOnly       bool          `json:"slaveOnly"`       // 只路由到从节点
	Cluster         bool          `json:"cluster"`         // 是否使用集群模式
	Protocol        int           `json:"protocol"`        // RESP 协议版本（2 或 3）
}

// DefaultGroupName 是默认配置分组名称。
const DefaultGroupName = "default"

// 默认连接池参数，与 GoFrame 适配器保持一致。
const (
	defaultPoolMaxIdle     = 10
	defaultPoolMaxActive   = 100
	defaultPoolIdleTimeout = 10 * time.Second
	defaultPoolWaitTimeout = 10 * time.Second
	defaultPoolMaxLifeTime = 30 * time.Second
	defaultDialTimeout     = 5 * time.Second
)

var (
	configMu      sync.RWMutex
	configGroups  = make(map[string]*Config)
	instanceMu    sync.Mutex
	instanceCache = make(map[string]*Redis)
)

// SetConfig 设置指定分组的全局配置，未传分组名时使用默认分组。
//
// 示例：
//
//	redis.SetConfig(&redis.Config{Address: "127.0.0.1:6379"})
func SetConfig(config *Config, name ...string) {
	group := DefaultGroupName
	if len(name) > 0 && name[0] != "" {
		group = name[0]
	}
	configMu.Lock()
	configGroups[group] = config
	configMu.Unlock()
}

// GetConfig 获取指定分组的配置，未传分组名时获取默认分组。
//
// 示例：
//
//	config, ok := redis.GetConfig()
func GetConfig(name ...string) (config *Config, ok bool) {
	group := DefaultGroupName
	if len(name) > 0 && name[0] != "" {
		group = name[0]
	}
	configMu.RLock()
	config, ok = configGroups[group]
	configMu.RUnlock()
	return config, ok
}

// RemoveConfig 删除指定分组的配置。
//
// 示例：
//
//	redis.RemoveConfig("default")
func RemoveConfig(name ...string) {
	group := DefaultGroupName
	if len(name) > 0 && name[0] != "" {
		group = name[0]
	}
	configMu.Lock()
	delete(configGroups, group)
	configMu.Unlock()
}

// ClearConfig 删除所有分组的配置。
//
// 示例：
//
//	redis.ClearConfig()
func ClearConfig() {
	configMu.Lock()
	configGroups = make(map[string]*Config)
	configMu.Unlock()
}

// ConfigFromMap 从 map 解析配置，字段名与 Config 的 json 标签一致。
//
// 小于 1 秒的时长值会按秒解释（例如 5 表示 5 秒）。
//
// 示例：
//
//	config, err := redis.ConfigFromMap(map[string]any{"address": "127.0.0.1:6379", "db": 1})
func ConfigFromMap(m map[string]any) (*Config, error) {
	config := &Config{}
	if err := conv.Scan(m, config); err != nil {
		return nil, fmt.Errorf("解析 Redis 配置失败：%w", err)
	}
	normalizeTimeout(&config.DialTimeout)
	normalizeTimeout(&config.WaitTimeout)
	normalizeTimeout(&config.WriteTimeout)
	normalizeTimeout(&config.ReadTimeout)
	normalizeTimeout(&config.IdleTimeout)
	normalizeTimeout(&config.MaxConnLifetime)
	if config.Protocol != 2 && config.Protocol != 3 {
		config.Protocol = 3
	}
	return config, nil
}

// SetConfigByMap 从 map 设置指定分组的全局配置。
//
// 示例：
//
//	_ = redis.SetConfigByMap(map[string]any{"address": "127.0.0.1:6379"})
func SetConfigByMap(m map[string]any, name ...string) error {
	config, err := ConfigFromMap(m)
	if err != nil {
		return err
	}
	SetConfig(config, name...)
	return nil
}

// Instance 获取指定分组的 Redis 客户端单例，未传分组名时使用默认分组。
//
// 示例：
//
//	client := redis.Instance()
func Instance(name ...string) *Redis {
	group := DefaultGroupName
	if len(name) > 0 && name[0] != "" {
		group = name[0]
	}
	instanceMu.Lock()
	defer instanceMu.Unlock()
	if client, ok := instanceCache[group]; ok {
		return client
	}
	config, ok := GetConfig(group)
	if !ok || config == nil {
		return nil
	}
	client, err := NewWithConfig(config)
	if err != nil {
		return nil
	}
	instanceCache[group] = client
	return client
}

// normalizeTimeout 把小于 1 秒的正数时长按秒解释。
func normalizeTimeout(duration *time.Duration) {
	if *duration > 0 && *duration < time.Second {
		*duration = *duration * time.Second
	}
}

// fillDefaultConfig 填充默认配置，并返回配置副本。
func fillDefaultConfig(config *Config) *Config {
	copied := *config
	if copied.MaxIdle == 0 {
		copied.MaxIdle = defaultPoolMaxIdle
	}
	if copied.MaxActive == 0 {
		copied.MaxActive = defaultPoolMaxActive
	}
	if copied.IdleTimeout == 0 {
		copied.IdleTimeout = defaultPoolIdleTimeout
	}
	if copied.WaitTimeout == 0 {
		copied.WaitTimeout = defaultPoolWaitTimeout
	}
	if copied.MaxConnLifetime == 0 {
		copied.MaxConnLifetime = defaultPoolMaxLifeTime
	}
	if copied.DialTimeout == 0 {
		copied.DialTimeout = defaultDialTimeout
	}
	if copied.WriteTimeout == 0 {
		copied.WriteTimeout = -1
	}
	if copied.ReadTimeout == 0 {
		copied.ReadTimeout = -1
	}
	if copied.TLSConfig == nil && copied.TLS {
		copied.TLSConfig = &tls.Config{InsecureSkipVerify: copied.TLSSkipVerify}
	}
	if copied.Protocol != 2 && copied.Protocol != 3 {
		copied.Protocol = 2
	}
	return &copied
}

// addresses 返回配置中的地址列表。
func (c *Config) addresses() []string {
	parts := strings.Split(c.Address, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if address := strings.TrimSpace(part); address != "" {
			result = append(result, address)
		}
	}
	return result
}
