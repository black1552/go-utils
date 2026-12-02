package redis

import (
	"context"
	"fmt"
	"sync"
)

// RedisRawClient 表示底层 Redis 客户端实例。
type RedisRawClient any

// AdapterFunc 用于根据配置创建 Redis 适配器。
type AdapterFunc func(config *Config) Adapter

// Adapter 是 Redis 适配器接口，聚合命令组与核心操作。
type Adapter interface {
	AdapterGroup
	AdapterOperation
}

// AdapterGroup 管理 Redis 各命令组。
type AdapterGroup interface {
	GroupGeneric() IGroupGeneric
	GroupHash() IGroupHash
	GroupList() IGroupList
	GroupPubSub() IGroupPubSub
	GroupScript() IGroupScript
	GroupSet() IGroupSet
	GroupSortedSet() IGroupSortedSet
	GroupString() IGroupString
}

// AdapterOperation 是 Redis 核心操作接口。
type AdapterOperation interface {
	Do(ctx context.Context, command string, args ...any) (*Result, error)
	Conn(ctx context.Context) (*Conn, error)
	Close(ctx context.Context) error
	Client() RedisRawClient
}

var (
	adapterFuncMu sync.RWMutex
	adapterFunc   AdapterFunc
)

// RegisterAdapterFunc 注册全局 Redis 适配器创建函数。
//
// 注册后 New 会使用该函数创建适配器；传入 nil 取消注册。
//
// 示例：
//
//	redis.RegisterAdapterFunc(func(config *redis.Config) redis.Adapter {
//		return redis.NewWithConfigMust(config)
//	})
func RegisterAdapterFunc(function AdapterFunc) {
	adapterFuncMu.Lock()
	adapterFunc = function
	adapterFuncMu.Unlock()
}

// currentAdapterFunc 返回已注册的适配器创建函数。
func currentAdapterFunc() AdapterFunc {
	adapterFuncMu.RLock()
	defer adapterFuncMu.RUnlock()
	return adapterFunc
}

// NewWithAdapter 使用指定适配器创建 Redis 客户端。
//
// 示例：
//
//	client, err := redis.NewWithAdapter(myAdapter)
func NewWithAdapter(adapter Adapter) (*Redis, error) {
	if adapter == nil {
		return nil, fmt.Errorf("Redis 适配器不能为空")
	}
	return &Redis{adapter: adapter}, nil
}

// SetAdapter 设置当前客户端使用的适配器。
//
// 示例：
//
//	client.SetAdapter(myAdapter)
func (r *Redis) SetAdapter(adapter Adapter) {
	if r == nil {
		return
	}
	r.adapter = adapter
}

// GetAdapter 返回当前客户端使用的适配器。
//
// 未设置自定义适配器时返回自身。
//
// 示例：
//
//	adapter := client.GetAdapter()
func (r *Redis) GetAdapter() Adapter {
	if r == nil {
		return nil
	}
	if r.adapter != nil {
		return r.adapter
	}
	return r
}

// Client 返回底层 Redis 客户端实例。
//
// 内置实现没有额外底层客户端，返回 nil；自定义适配器可返回其原生客户端。
//
// 示例：
//
//	raw := client.Client()
func (r *Redis) Client() RedisRawClient {
	if r == nil {
		return nil
	}
	if r.adapter != nil {
		return r.adapter.Client()
	}
	return nil
}
