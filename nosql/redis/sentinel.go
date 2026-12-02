package redis

import (
	"context"
	"fmt"
	"net"
	"sync"
)

// sentinelResolver 通过 Redis Sentinel 发现主节点地址。
type sentinelResolver struct {
	config  *Config
	mu      sync.Mutex
	address string
}

// newSentinelResolver 创建哨兵解析器并立即解析一次主节点地址。
func newSentinelResolver(config *Config) (*sentinelResolver, error) {
	resolver := &sentinelResolver{config: config}
	if _, err := resolver.masterAddress(context.Background()); err != nil {
		return nil, err
	}
	return resolver, nil
}

// masterAddress 返回当前缓存的主节点地址，缓存失效时重新查询哨兵。
func (r *sentinelResolver) masterAddress(ctx context.Context) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.address != "" {
		return r.address, nil
	}
	address, err := r.resolve(ctx)
	if err != nil {
		return "", err
	}
	r.address = address
	return address, nil
}

// invalidate 使缓存的主节点地址失效。
func (r *sentinelResolver) invalidate() {
	r.mu.Lock()
	r.address = ""
	r.mu.Unlock()
}

// resolve 依次询问哨兵节点，返回主节点的 host:port。
func (r *sentinelResolver) resolve(ctx context.Context) (string, error) {
	var lastErr error
	for _, sentinelAddress := range r.config.addresses() {
		config := *r.config
		config.Address = sentinelAddress
		config.Cluster = false
		config.MasterName = ""
		config.User = r.config.SentinelUser
		config.Pass = r.config.SentinelPass
		config.MaxActive = 1
		config.MaxIdle = 1

		client, err := NewWithConfig(&config)
		if err != nil {
			lastErr = err
			continue
		}
		reply, err := client.Do(ctx, "SENTINEL", "get-master-addr-by-name", r.config.MasterName)
		_ = client.Close(ctx)
		if err != nil {
			lastErr = err
			continue
		}

		values := reply.Values()
		if len(values) >= 2 && values[0].String() != "" && values[1].String() != "" {
			return net.JoinHostPort(values[0].String(), values[1].String()), nil
		}
		lastErr = fmt.Errorf("哨兵 %s 返回的主节点地址无效", sentinelAddress)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("未配置哨兵地址")
	}
	return "", fmt.Errorf("获取 Redis 主节点地址失败：%w", lastErr)
}
