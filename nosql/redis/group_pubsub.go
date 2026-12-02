package redis

import "context"

// IGroupPubSub 管理 Redis 发布订阅命令。
type IGroupPubSub interface {
	Publish(ctx context.Context, channel string, message any) (int64, error)
	Subscribe(ctx context.Context, channel string, channels ...string) (*Conn, []*Subscription, error)
	PSubscribe(ctx context.Context, pattern string, patterns ...string) (*Conn, []*Subscription, error)
}

// GroupPubSub 实现发布订阅命令组。
type GroupPubSub struct {
	redis *Redis
}

// Publish 向频道发布消息。
func (g *GroupPubSub) Publish(ctx context.Context, channel string, message any) (int64, error) {
	return g.redis.Publish(ctx, channel, message)
}

// Subscribe 订阅频道并返回独占连接。
func (g *GroupPubSub) Subscribe(ctx context.Context, channel string, channels ...string) (*Conn, []*Subscription, error) {
	return g.redis.Subscribe(ctx, channel, channels...)
}

// PSubscribe 按模式订阅频道并返回独占连接。
func (g *GroupPubSub) PSubscribe(ctx context.Context, pattern string, patterns ...string) (*Conn, []*Subscription, error) {
	return g.redis.PSubscribe(ctx, pattern, patterns...)
}
