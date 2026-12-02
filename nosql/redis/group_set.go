package redis

import "context"

// GroupSet 实现集合命令组。
type GroupSet struct {
	redis *Redis
}

// SAdd 向集合添加成员。
func (g *GroupSet) SAdd(ctx context.Context, key string, member any, members ...any) (int64, error) {
	args := append([]any{key, member}, members...)
	return g.redis.int64Command(ctx, "SADD", args...)
}

// SIsMember 判断成员是否在集合中。
func (g *GroupSet) SIsMember(ctx context.Context, key string, member any) (int64, error) {
	return g.redis.int64Command(ctx, "SISMEMBER", key, member)
}

// SPop 随机弹出集合成员。
func (g *GroupSet) SPop(ctx context.Context, key string, count ...int) (*Result, error) {
	args := []any{key}
	if len(count) > 0 {
		args = append(args, count[0])
	}
	return g.redis.Do(ctx, "SPOP", args...)
}

// SRandMember 随机返回集合成员。
func (g *GroupSet) SRandMember(ctx context.Context, key string, count ...int) (*Result, error) {
	args := []any{key}
	if len(count) > 0 {
		args = append(args, count[0])
	}
	return g.redis.Do(ctx, "SRANDMEMBER", args...)
}

// SRem 删除集合成员。
func (g *GroupSet) SRem(ctx context.Context, key string, member any, members ...any) (int64, error) {
	args := append([]any{key, member}, members...)
	return g.redis.int64Command(ctx, "SREM", args...)
}

// SMove 把成员从 source 移动到 destination。
func (g *GroupSet) SMove(ctx context.Context, source, destination string, member any) (int64, error) {
	return g.redis.int64Command(ctx, "SMOVE", source, destination, member)
}

// SCard 返回集合成员数量。
func (g *GroupSet) SCard(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "SCARD", key)
}

// SMembers 返回集合所有成员。
func (g *GroupSet) SMembers(ctx context.Context, key string) ([]*Result, error) {
	reply, err := g.redis.Do(ctx, "SMEMBERS", key)
	return g.redis.resultValues(reply, err)
}

// SMIsMember 批量判断成员是否在集合中。
func (g *GroupSet) SMIsMember(ctx context.Context, key, member any, members ...any) ([]int, error) {
	args := append([]any{key, member}, members...)
	reply, err := g.redis.Do(ctx, "SMISMEMBER", args...)
	if err != nil {
		return nil, err
	}
	values := reply.Values()
	result := make([]int, 0, len(values))
	for _, value := range values {
		result = append(result, value.Int())
	}
	return result, nil
}

// SInter 返回多个集合的交集。
func (g *GroupSet) SInter(ctx context.Context, key string, keys ...string) ([]*Result, error) {
	args := append([]any{key}, stringArgs(keys)...)
	reply, err := g.redis.Do(ctx, "SINTER", args...)
	return g.redis.resultValues(reply, err)
}

// SInterStore 把交集保存到 destination。
func (g *GroupSet) SInterStore(ctx context.Context, destination string, key string, keys ...string) (int64, error) {
	args := append([]any{destination, key}, stringArgs(keys)...)
	return g.redis.int64Command(ctx, "SINTERSTORE", args...)
}

// SUnion 返回多个集合的并集。
func (g *GroupSet) SUnion(ctx context.Context, key string, keys ...string) ([]*Result, error) {
	args := append([]any{key}, stringArgs(keys)...)
	reply, err := g.redis.Do(ctx, "SUNION", args...)
	return g.redis.resultValues(reply, err)
}

// SUnionStore 把并集保存到 destination。
func (g *GroupSet) SUnionStore(ctx context.Context, destination, key string, keys ...string) (int64, error) {
	args := append([]any{destination, key}, stringArgs(keys)...)
	return g.redis.int64Command(ctx, "SUNIONSTORE", args...)
}

// SDiff 返回多个集合的差集。
func (g *GroupSet) SDiff(ctx context.Context, key string, keys ...string) ([]*Result, error) {
	args := append([]any{key}, stringArgs(keys)...)
	reply, err := g.redis.Do(ctx, "SDIFF", args...)
	return g.redis.resultValues(reply, err)
}

// SDiffStore 把差集保存到 destination。
func (g *GroupSet) SDiffStore(ctx context.Context, destination string, key string, keys ...string) (int64, error) {
	args := append([]any{destination, key}, stringArgs(keys)...)
	return g.redis.int64Command(ctx, "SDIFFSTORE", args...)
}

// stringArgs 把字符串切片转换为 []any。
func stringArgs(values []string) []any {
	result := make([]any, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}
