package redis

import "context"

// GroupHash 实现哈希命令组。
type GroupHash struct {
	redis *Redis
}

// HSet 批量设置哈希字段。
func (g *GroupHash) HSet(ctx context.Context, key string, fields map[string]any) (int64, error) {
	args := []any{key}
	for field, value := range fields {
		args = append(args, field, value)
	}
	return g.redis.int64Command(ctx, "HSET", args...)
}

// HSetNX 仅当字段不存在时设置。
func (g *GroupHash) HSetNX(ctx context.Context, key, field string, value any) (int64, error) {
	return g.redis.int64Command(ctx, "HSETNX", key, field, value)
}

// HGet 获取哈希字段值。
func (g *GroupHash) HGet(ctx context.Context, key, field string) (*Result, error) {
	return g.redis.Do(ctx, "HGET", key, field)
}

// HStrLen 返回哈希字段值的长度。
func (g *GroupHash) HStrLen(ctx context.Context, key, field string) (int64, error) {
	return g.redis.int64Command(ctx, "HSTRLEN", key, field)
}

// HExists 判断哈希字段是否存在。
func (g *GroupHash) HExists(ctx context.Context, key, field string) (int64, error) {
	return g.redis.int64Command(ctx, "HEXISTS", key, field)
}

// HDel 删除哈希字段。
func (g *GroupHash) HDel(ctx context.Context, key string, fields ...string) (int64, error) {
	args := []any{key}
	for _, field := range fields {
		args = append(args, field)
	}
	return g.redis.int64Command(ctx, "HDEL", args...)
}

// HLen 返回哈希字段数量。
func (g *GroupHash) HLen(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "HLEN", key)
}

// HIncrBy 将哈希字段增加指定整数。
func (g *GroupHash) HIncrBy(ctx context.Context, key, field string, increment int64) (int64, error) {
	return g.redis.int64Command(ctx, "HINCRBY", key, field, increment)
}

// HIncrByFloat 将哈希字段增加指定浮点数。
func (g *GroupHash) HIncrByFloat(ctx context.Context, key, field string, increment float64) (float64, error) {
	return g.redis.float64Command(ctx, "HINCRBYFLOAT", key, field, formatFloat(increment))
}

// HMSet 批量设置哈希字段。
func (g *GroupHash) HMSet(ctx context.Context, key string, fields map[string]any) error {
	args := []any{key}
	for field, value := range fields {
		args = append(args, field, value)
	}
	_, err := g.redis.Do(ctx, "HSET", args...)
	return err
}

// HMGet 批量获取哈希字段值。
func (g *GroupHash) HMGet(ctx context.Context, key string, fields ...string) ([]*Result, error) {
	args := []any{key}
	for _, field := range fields {
		args = append(args, field)
	}
	reply, err := g.redis.Do(ctx, "HMGET", args...)
	return g.redis.resultValues(reply, err)
}

// HKeys 返回所有哈希字段名。
func (g *GroupHash) HKeys(ctx context.Context, key string) ([]string, error) {
	reply, err := g.redis.Do(ctx, "HKEYS", key)
	if err != nil {
		return nil, err
	}
	return reply.Strings(), nil
}

// HVals 返回所有哈希字段值。
func (g *GroupHash) HVals(ctx context.Context, key string) ([]*Result, error) {
	reply, err := g.redis.Do(ctx, "HVALS", key)
	return g.redis.resultValues(reply, err)
}

// HGetAll 返回所有哈希字段与值。
func (g *GroupHash) HGetAll(ctx context.Context, key string) (*Result, error) {
	return g.redis.Do(ctx, "HGETALL", key)
}
