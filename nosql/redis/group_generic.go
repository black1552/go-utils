package redis

import (
	"context"
	"strconv"
	"time"
)

// GroupGeneric 实现通用命令组。
type GroupGeneric struct {
	redis *Redis
}

// Copy 复制 key。
func (g *GroupGeneric) Copy(ctx context.Context, source, destination string, option ...CopyOption) (int64, error) {
	args := []any{source, destination}
	if len(option) > 0 {
		opt := option[0]
		if opt.DB != 0 {
			args = append(args, "DB", opt.DB)
		}
		if opt.REPLACE {
			args = append(args, "REPLACE")
		}
	}
	return g.redis.int64Command(ctx, "COPY", args...)
}

// Exists 返回存在 key 的数量。
func (g *GroupGeneric) Exists(ctx context.Context, keys ...string) (int64, error) {
	return g.redis.int64Command(ctx, "EXISTS", stringArgs(keys)...)
}

// Type 返回 key 的类型。
func (g *GroupGeneric) Type(ctx context.Context, key string) (string, error) {
	return g.redis.stringCommand(ctx, "TYPE", key)
}

// Unlink 异步删除 key。
func (g *GroupGeneric) Unlink(ctx context.Context, keys ...string) (int64, error) {
	return g.redis.int64Command(ctx, "UNLINK", stringArgs(keys)...)
}

// Rename 重命名 key。
func (g *GroupGeneric) Rename(ctx context.Context, key, newKey string) error {
	_, err := g.redis.Do(ctx, "RENAME", key, newKey)
	return err
}

// RenameNX 仅当 newKey 不存在时重命名。
func (g *GroupGeneric) RenameNX(ctx context.Context, key, newKey string) (int64, error) {
	return g.redis.int64Command(ctx, "RENAMENX", key, newKey)
}

// Move 把 key 移动到指定数据库。
func (g *GroupGeneric) Move(ctx context.Context, key string, db int) (int64, error) {
	return g.redis.int64Command(ctx, "MOVE", key, db)
}

// Del 删除 key。
func (g *GroupGeneric) Del(ctx context.Context, keys ...string) (int64, error) {
	return g.redis.int64Command(ctx, "DEL", stringArgs(keys)...)
}

// RandomKey 随机返回一个 key。
func (g *GroupGeneric) RandomKey(ctx context.Context) (string, error) {
	return g.redis.stringCommand(ctx, "RANDOMKEY")
}

// DBSize 返回当前数据库 key 数量。
func (g *GroupGeneric) DBSize(ctx context.Context) (int64, error) {
	return g.redis.int64Command(ctx, "DBSIZE")
}

// Keys 返回匹配模式的 key 列表。
func (g *GroupGeneric) Keys(ctx context.Context, pattern string) ([]string, error) {
	reply, err := g.redis.Do(ctx, "KEYS", pattern)
	if err != nil {
		return nil, err
	}
	return reply.Strings(), nil
}

// Scan 增量遍历 key。
func (g *GroupGeneric) Scan(ctx context.Context, cursor uint64, option ...ScanOption) (uint64, []string, error) {
	args := []any{strconv.FormatUint(cursor, 10)}
	args = appendScanOptions(args, option...)
	reply, err := g.redis.Do(ctx, "SCAN", args...)
	if err != nil {
		return 0, nil, err
	}
	values := reply.Values()
	if len(values) < 2 {
		return 0, nil, nil
	}
	next, _ := strconv.ParseUint(values[0].String(), 10, 64)
	return next, values[1].Strings(), nil
}

// FlushDB 清空当前数据库。
func (g *GroupGeneric) FlushDB(ctx context.Context, option ...FlushOp) error {
	args := []any{}
	if len(option) > 0 {
		args = append(args, string(option[0]))
	}
	_, err := g.redis.Do(ctx, "FLUSHDB", args...)
	return err
}

// FlushAll 清空所有数据库。
func (g *GroupGeneric) FlushAll(ctx context.Context, option ...FlushOp) error {
	args := []any{}
	if len(option) > 0 {
		args = append(args, string(option[0]))
	}
	_, err := g.redis.Do(ctx, "FLUSHALL", args...)
	return err
}

// Expire 设置 key 的秒级过期时间。
func (g *GroupGeneric) Expire(ctx context.Context, key string, seconds int64, option ...ExpireOption) (int64, error) {
	args := appendExpireOptions([]any{key, seconds}, option...)
	return g.redis.int64Command(ctx, "EXPIRE", args...)
}

// ExpireAt 设置 key 在指定时间过期。
func (g *GroupGeneric) ExpireAt(ctx context.Context, key string, expireTime time.Time, option ...ExpireOption) (int64, error) {
	args := appendExpireOptions([]any{key, formatTimeUnix(expireTime)}, option...)
	return g.redis.int64Command(ctx, "EXPIREAT", args...)
}

// ExpireTime 返回 key 的秒级过期时间戳。
func (g *GroupGeneric) ExpireTime(ctx context.Context, key string) (*Result, error) {
	return g.redis.Do(ctx, "EXPIRETIME", key)
}

// TTL 返回 key 的剩余秒级 TTL。
func (g *GroupGeneric) TTL(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "TTL", key)
}

// Persist 移除 key 的过期时间。
func (g *GroupGeneric) Persist(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "PERSIST", key)
}

// PExpire 设置 key 的毫秒级过期时间。
func (g *GroupGeneric) PExpire(ctx context.Context, key string, milliseconds int64, option ...ExpireOption) (int64, error) {
	args := appendExpireOptions([]any{key, milliseconds}, option...)
	return g.redis.int64Command(ctx, "PEXPIRE", args...)
}

// PExpireAt 设置 key 在指定时间过期（毫秒）。
func (g *GroupGeneric) PExpireAt(ctx context.Context, key string, expireTime time.Time, option ...ExpireOption) (int64, error) {
	args := appendExpireOptions([]any{key, formatTimeUnixMilli(expireTime)}, option...)
	return g.redis.int64Command(ctx, "PEXPIREAT", args...)
}

// PExpireTime 返回 key 的毫秒级过期时间戳。
func (g *GroupGeneric) PExpireTime(ctx context.Context, key string) (*Result, error) {
	return g.redis.Do(ctx, "PEXPIRETIME", key)
}

// PTTL 返回 key 的剩余毫秒级 TTL。
func (g *GroupGeneric) PTTL(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "PTTL", key)
}
