package redis

import "context"

// GroupList 实现列表命令组。
type GroupList struct {
	redis *Redis
}

// LPush 从左侧插入一个或多个元素。
func (g *GroupList) LPush(ctx context.Context, key string, values ...any) (int64, error) {
	args := append([]any{key}, values...)
	return g.redis.int64Command(ctx, "LPUSH", args...)
}

// LPushX 仅当列表存在时从左侧插入元素。
func (g *GroupList) LPushX(ctx context.Context, key string, element any, elements ...any) (int64, error) {
	args := append([]any{key, element}, elements...)
	return g.redis.int64Command(ctx, "LPUSHX", args...)
}

// RPush 从右侧插入一个或多个元素。
func (g *GroupList) RPush(ctx context.Context, key string, values ...any) (int64, error) {
	args := append([]any{key}, values...)
	return g.redis.int64Command(ctx, "RPUSH", args...)
}

// RPushX 仅当列表存在时从右侧插入元素。
func (g *GroupList) RPushX(ctx context.Context, key string, value any) (int64, error) {
	return g.redis.int64Command(ctx, "RPUSHX", key, value)
}

// LPop 从左侧弹出一个或多个元素。
func (g *GroupList) LPop(ctx context.Context, key string, count ...int) (*Result, error) {
	args := []any{key}
	if len(count) > 0 {
		args = append(args, count[0])
	}
	return g.redis.Do(ctx, "LPOP", args...)
}

// RPop 从右侧弹出一个或多个元素。
func (g *GroupList) RPop(ctx context.Context, key string, count ...int) (*Result, error) {
	args := []any{key}
	if len(count) > 0 {
		args = append(args, count[0])
	}
	return g.redis.Do(ctx, "RPOP", args...)
}

// LRem 删除列表中与 value 相等的元素。
func (g *GroupList) LRem(ctx context.Context, key string, count int64, value any) (int64, error) {
	return g.redis.int64Command(ctx, "LREM", key, count, value)
}

// LLen 返回列表长度。
func (g *GroupList) LLen(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "LLEN", key)
}

// LIndex 返回指定索引的元素。
func (g *GroupList) LIndex(ctx context.Context, key string, index int64) (*Result, error) {
	return g.redis.Do(ctx, "LINDEX", key, index)
}

// LInsert 在 pivot 元素前或后插入 value。
func (g *GroupList) LInsert(ctx context.Context, key string, op LInsertOp, pivot, value any) (int64, error) {
	return g.redis.int64Command(ctx, "LINSERT", key, string(op), pivot, value)
}

// LSet 设置指定索引的元素。
func (g *GroupList) LSet(ctx context.Context, key string, index int64, value any) (*Result, error) {
	return g.redis.Do(ctx, "LSET", key, index, value)
}

// LRange 返回指定范围内的元素。
func (g *GroupList) LRange(ctx context.Context, key string, start, stop int64) ([]*Result, error) {
	reply, err := g.redis.Do(ctx, "LRANGE", key, start, stop)
	return g.redis.resultValues(reply, err)
}

// LTrim 截取列表保留指定范围。
func (g *GroupList) LTrim(ctx context.Context, key string, start, stop int64) error {
	_, err := g.redis.Do(ctx, "LTRIM", key, start, stop)
	return err
}

// BLPop 阻塞式从左侧弹出元素。
func (g *GroupList) BLPop(ctx context.Context, timeout int64, keys ...string) ([]*Result, error) {
	args := make([]any, 0, len(keys)+1)
	for _, key := range keys {
		args = append(args, key)
	}
	args = append(args, timeout)
	reply, err := g.redis.Do(ctx, "BLPOP", args...)
	return g.redis.resultValues(reply, err)
}

// BRPop 阻塞式从右侧弹出元素。
func (g *GroupList) BRPop(ctx context.Context, timeout int64, keys ...string) ([]*Result, error) {
	args := make([]any, 0, len(keys)+1)
	for _, key := range keys {
		args = append(args, key)
	}
	args = append(args, timeout)
	reply, err := g.redis.Do(ctx, "BRPOP", args...)
	return g.redis.resultValues(reply, err)
}

// RPopLPush 从 source 右侧弹出一个元素并插入 destination 左侧。
func (g *GroupList) RPopLPush(ctx context.Context, source, destination string) (*Result, error) {
	return g.redis.Do(ctx, "RPOPLPUSH", source, destination)
}

// BRPopLPush 阻塞式执行 RPopLPush。
func (g *GroupList) BRPopLPush(ctx context.Context, source, destination string, timeout int64) (*Result, error) {
	return g.redis.Do(ctx, "BRPOPLPUSH", source, destination, timeout)
}
