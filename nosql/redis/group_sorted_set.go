package redis

import "context"

// GroupSortedSet 实现有序集合命令组。
type GroupSortedSet struct {
	redis *Redis
}

// ZAdd 添加或更新有序集合成员。
func (g *GroupSortedSet) ZAdd(ctx context.Context, key string, option *ZAddOption, member ZAddMember, members ...ZAddMember) (*Result, error) {
	args := []any{key}
	args = appendZAddOptions(args, option)
	args = append(args, formatFloat(member.Score), member.Member)
	for _, item := range members {
		args = append(args, formatFloat(item.Score), item.Member)
	}
	return g.redis.Do(ctx, "ZADD", args...)
}

// ZScore 返回成员分数。
func (g *GroupSortedSet) ZScore(ctx context.Context, key string, member any) (float64, error) {
	return g.redis.float64Command(ctx, "ZSCORE", key, member)
}

// ZIncrBy 增加成员分数。
func (g *GroupSortedSet) ZIncrBy(ctx context.Context, key string, increment float64, member any) (float64, error) {
	return g.redis.float64Command(ctx, "ZINCRBY", key, formatFloat(increment), member)
}

// ZCard 返回有序集合成员数量。
func (g *GroupSortedSet) ZCard(ctx context.Context, key string) (int64, error) {
	return g.redis.int64Command(ctx, "ZCARD", key)
}

// ZCount 返回指定分数区间内的成员数量。
func (g *GroupSortedSet) ZCount(ctx context.Context, key string, min, max string) (int64, error) {
	return g.redis.int64Command(ctx, "ZCOUNT", key, min, max)
}

// ZRange 返回指定范围内的成员。
func (g *GroupSortedSet) ZRange(ctx context.Context, key string, start, stop any, option ...ZRangeOption) ([]*Result, error) {
	args := []any{key, start, stop}
	args = appendZRangeOptions(args, option...)
	reply, err := g.redis.Do(ctx, "ZRANGE", args...)
	return g.redis.resultValues(reply, err)
}

// ZRevRange 返回逆序范围内的成员。
func (g *GroupSortedSet) ZRevRange(ctx context.Context, key string, start, stop int64, option ...ZRevRangeOption) (*Result, error) {
	args := []any{key, start, stop}
	if len(option) > 0 && option[0].WithScores {
		args = append(args, "WITHSCORES")
	}
	return g.redis.Do(ctx, "ZREVRANGE", args...)
}

// ZRank 返回成员排名。
func (g *GroupSortedSet) ZRank(ctx context.Context, key string, member any) (int64, error) {
	return g.redis.int64Command(ctx, "ZRANK", key, member)
}

// ZRevRank 返回成员逆序排名。
func (g *GroupSortedSet) ZRevRank(ctx context.Context, key string, member any) (int64, error) {
	return g.redis.int64Command(ctx, "ZREVRANK", key, member)
}

// ZRem 删除有序集合成员。
func (g *GroupSortedSet) ZRem(ctx context.Context, key string, member any, members ...any) (int64, error) {
	args := append([]any{key, member}, members...)
	return g.redis.int64Command(ctx, "ZREM", args...)
}

// ZRemRangeByRank 按排名范围删除成员。
func (g *GroupSortedSet) ZRemRangeByRank(ctx context.Context, key string, start, stop int64) (int64, error) {
	return g.redis.int64Command(ctx, "ZREMRANGEBYRANK", key, start, stop)
}

// ZRemRangeByScore 按分数范围删除成员。
func (g *GroupSortedSet) ZRemRangeByScore(ctx context.Context, key string, min, max string) (int64, error) {
	return g.redis.int64Command(ctx, "ZREMRANGEBYSCORE", key, min, max)
}

// ZRemRangeByLex 按字典范围删除成员。
func (g *GroupSortedSet) ZRemRangeByLex(ctx context.Context, key string, min, max string) (int64, error) {
	return g.redis.int64Command(ctx, "ZREMRANGEBYLEX", key, min, max)
}

// ZLexCount 返回字典区间内的成员数量。
func (g *GroupSortedSet) ZLexCount(ctx context.Context, key, min, max string) (int64, error) {
	return g.redis.int64Command(ctx, "ZLEXCOUNT", key, min, max)
}
