package redis

import "context"

// GroupString 实现字符串命令组。
type GroupString struct {
	redis *Redis
}

// Set 设置 key 的值，支持 NX/XX/GET 与过期时间选项。
func (g *GroupString) Set(ctx context.Context, key string, value any, option ...SetOption) (*Result, error) {
	args := []any{key, value}
	if len(option) > 0 {
		opt := option[0]
		if opt.NX {
			args = append(args, "NX")
		}
		if opt.XX {
			args = append(args, "XX")
		}
		if opt.Get {
			args = append(args, "GET")
		}
		args = appendTTL(args, opt.TTLOption)
	}
	return g.redis.Do(ctx, "SET", args...)
}

// SetNX 仅在 key 不存在时设置值。
func (g *GroupString) SetNX(ctx context.Context, key string, value any) (bool, error) {
	return g.redis.boolCommand(ctx, "SET", key, value, "NX")
}

// SetEX 设置值并指定秒级过期时间。
func (g *GroupString) SetEX(ctx context.Context, key string, value any, ttlInSeconds int64) error {
	_, err := g.redis.Do(ctx, "SET", key, value, "EX", ttlInSeconds)
	return err
}

// Get 获取 key 的值。
func (g *GroupString) Get(ctx context.Context, key string) (*Result, error) {
	return g.redis.Do(ctx, "GET", key)
}

// GetDel 获取 key 的值并删除 key。
func (g *GroupString) GetDel(ctx context.Context, key string) (*Result, error) {
	return g.redis.Do(ctx, "GETDEL", key)
}

// GetEX 获取 key 的值并可更新过期时间。
func (g *GroupString) GetEX(ctx context.Context, key string, option ...GetEXOption) (*Result, error) {
	args := []any{key}
	if len(option) > 0 {
		opt := option[0]
		args = appendTTL(args, opt.TTLOption)
		if opt.Persist {
			args = append(args, "PERSIST")
		}
	}
	return g.redis.Do(ctx, "GETEX", args...)
}

// GetSet 设置新值并返回旧值。
func (g *GroupString) GetSet(ctx context.Context, key string, value any) (*Result, error) {
	return g.redis.Do(ctx, "GETSET", key, value)
}

// StrLen 返回字符串长度。
func (g *GroupString) StrLen(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "STRLEN", key)
}

// Append 追加字符串并返回追加后的长度。
func (g *GroupString) Append(ctx context.Context, key string, value string) (int64, error) {
	return g.redis.int64Command(ctx, "APPEND", key, value)
}

// SetRange 从指定偏移量开始覆盖字符串。
func (g *GroupString) SetRange(ctx context.Context, key string, offset int64, value string) (int64, error) {
	return g.redis.int64Command(ctx, "SETRANGE", key, offset, value)
}

// GetRange 返回字符串的子串。
func (g *GroupString) GetRange(ctx context.Context, key string, start, end int64) (string, error) {
	return g.redis.stringCommand(ctx, "GETRANGE", key, start, end)
}

// Incr 将 key 的值加 1。
func (g *GroupString) Incr(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "INCR", key)
}

// IncrBy 将 key 的值增加指定整数。
func (g *GroupString) IncrBy(ctx context.Context, key string, increment int64) (int64, error) {
	return g.redis.int64Command(ctx, "INCRBY", key, increment)
}

// IncrByFloat 将 key 的值增加指定浮点数。
func (g *GroupString) IncrByFloat(ctx context.Context, key string, increment float64) (float64, error) {
	return g.redis.float64Command(ctx, "INCRBYFLOAT", key, formatFloat(increment))
}

// Decr 将 key 的值减 1。
func (g *GroupString) Decr(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "DECR", key)
}

// DecrBy 将 key 的值减少指定整数。
func (g *GroupString) DecrBy(ctx context.Context, key string, decrement int64) (int64, error) {
	return g.redis.int64Command(ctx, "DECRBY", key, decrement)
}

// MSet 批量设置键值。
func (g *GroupString) MSet(ctx context.Context, keyValueMap map[string]any) error {
	args := make([]any, 0, len(keyValueMap)*2)
	for key, value := range keyValueMap {
		args = append(args, key, value)
	}
	_, err := g.redis.Do(ctx, "MSET", args...)
	return err
}

// MSetNX 批量设置键值，仅当所有 key 都不存在时生效。
func (g *GroupString) MSetNX(ctx context.Context, keyValueMap map[string]any) (bool, error) {
	args := make([]any, 0, len(keyValueMap)*2)
	for key, value := range keyValueMap {
		args = append(args, key, value)
	}
	reply, err := g.redis.Do(ctx, "MSETNX", args...)
	if err != nil {
		return false, err
	}
	return reply.Int64() == 1, nil
}

// MGet 批量获取值，返回 key 到结果的映射。
func (g *GroupString) MGet(ctx context.Context, keys ...string) (map[string]*Result, error) {
	args := make([]any, 0, len(keys))
	for _, key := range keys {
		args = append(args, key)
	}
	reply, err := g.redis.Do(ctx, "MGET", args...)
	if err != nil {
		return nil, err
	}
	values := reply.Values()
	result := make(map[string]*Result, len(keys))
	for index, key := range keys {
		if index < len(values) {
			result[key] = values[index]
		} else {
			result[key] = newResult(nil)
		}
	}
	return result, nil
}
