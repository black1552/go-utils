package redis

import (
	"context"
	"time"
)

// IGroupString 管理 Redis 字符串命令。
type IGroupString interface {
	Set(ctx context.Context, key string, value any, option ...SetOption) (*Result, error)
	SetNX(ctx context.Context, key string, value any) (bool, error)
	SetEX(ctx context.Context, key string, value any, ttlInSeconds int64) error
	Get(ctx context.Context, key string) (*Result, error)
	GetDel(ctx context.Context, key string) (*Result, error)
	GetEX(ctx context.Context, key string, option ...GetEXOption) (*Result, error)
	GetSet(ctx context.Context, key string, value any) (*Result, error)
	StrLen(ctx context.Context, key string) (int64, error)
	Append(ctx context.Context, key string, value string) (int64, error)
	SetRange(ctx context.Context, key string, offset int64, value string) (int64, error)
	GetRange(ctx context.Context, key string, start, end int64) (string, error)
	Incr(ctx context.Context, key string) (int64, error)
	IncrBy(ctx context.Context, key string, increment int64) (int64, error)
	IncrByFloat(ctx context.Context, key string, increment float64) (float64, error)
	Decr(ctx context.Context, key string) (int64, error)
	DecrBy(ctx context.Context, key string, decrement int64) (int64, error)
	MSet(ctx context.Context, keyValueMap map[string]any) error
	MSetNX(ctx context.Context, keyValueMap map[string]any) (bool, error)
	MGet(ctx context.Context, keys ...string) (map[string]*Result, error)
}

// IGroupHash 管理 Redis 哈希命令。
type IGroupHash interface {
	HSet(ctx context.Context, key string, fields map[string]any) (int64, error)
	HSetNX(ctx context.Context, key, field string, value any) (int64, error)
	HGet(ctx context.Context, key, field string) (*Result, error)
	HStrLen(ctx context.Context, key, field string) (int64, error)
	HExists(ctx context.Context, key, field string) (int64, error)
	HDel(ctx context.Context, key string, fields ...string) (int64, error)
	HLen(ctx context.Context, key string) (int64, error)
	HIncrBy(ctx context.Context, key, field string, increment int64) (int64, error)
	HIncrByFloat(ctx context.Context, key, field string, increment float64) (float64, error)
	HMSet(ctx context.Context, key string, fields map[string]any) error
	HMGet(ctx context.Context, key string, fields ...string) ([]*Result, error)
	HKeys(ctx context.Context, key string) ([]string, error)
	HVals(ctx context.Context, key string) ([]*Result, error)
	HGetAll(ctx context.Context, key string) (*Result, error)
}

// IGroupList 管理 Redis 列表命令。
type IGroupList interface {
	LPush(ctx context.Context, key string, values ...any) (int64, error)
	LPushX(ctx context.Context, key string, element any, elements ...any) (int64, error)
	RPush(ctx context.Context, key string, values ...any) (int64, error)
	RPushX(ctx context.Context, key string, value any) (int64, error)
	LPop(ctx context.Context, key string, count ...int) (*Result, error)
	RPop(ctx context.Context, key string, count ...int) (*Result, error)
	LRem(ctx context.Context, key string, count int64, value any) (int64, error)
	LLen(ctx context.Context, key string) (int64, error)
	LIndex(ctx context.Context, key string, index int64) (*Result, error)
	LInsert(ctx context.Context, key string, op LInsertOp, pivot, value any) (int64, error)
	LSet(ctx context.Context, key string, index int64, value any) (*Result, error)
	LRange(ctx context.Context, key string, start, stop int64) ([]*Result, error)
	LTrim(ctx context.Context, key string, start, stop int64) error
	BLPop(ctx context.Context, timeout int64, keys ...string) ([]*Result, error)
	BRPop(ctx context.Context, timeout int64, keys ...string) ([]*Result, error)
	RPopLPush(ctx context.Context, source, destination string) (*Result, error)
	BRPopLPush(ctx context.Context, source, destination string, timeout int64) (*Result, error)
}

// IGroupSet 管理 Redis 集合命令。
type IGroupSet interface {
	SAdd(ctx context.Context, key string, member any, members ...any) (int64, error)
	SIsMember(ctx context.Context, key string, member any) (int64, error)
	SPop(ctx context.Context, key string, count ...int) (*Result, error)
	SRandMember(ctx context.Context, key string, count ...int) (*Result, error)
	SRem(ctx context.Context, key string, member any, members ...any) (int64, error)
	SMove(ctx context.Context, source, destination string, member any) (int64, error)
	SCard(ctx context.Context, key string) (int64, error)
	SMembers(ctx context.Context, key string) ([]*Result, error)
	SMIsMember(ctx context.Context, key, member any, members ...any) ([]int, error)
	SInter(ctx context.Context, key string, keys ...string) ([]*Result, error)
	SInterStore(ctx context.Context, destination string, key string, keys ...string) (int64, error)
	SUnion(ctx context.Context, key string, keys ...string) ([]*Result, error)
	SUnionStore(ctx context.Context, destination, key string, keys ...string) (int64, error)
	SDiff(ctx context.Context, key string, keys ...string) ([]*Result, error)
	SDiffStore(ctx context.Context, destination string, key string, keys ...string) (int64, error)
}

// IGroupSortedSet 管理 Redis 有序集合命令。
type IGroupSortedSet interface {
	ZAdd(ctx context.Context, key string, option *ZAddOption, member ZAddMember, members ...ZAddMember) (*Result, error)
	ZScore(ctx context.Context, key string, member any) (float64, error)
	ZIncrBy(ctx context.Context, key string, increment float64, member any) (float64, error)
	ZCard(ctx context.Context, key string) (int64, error)
	ZCount(ctx context.Context, key string, min, max string) (int64, error)
	ZRange(ctx context.Context, key string, start, stop any, option ...ZRangeOption) ([]*Result, error)
	ZRevRange(ctx context.Context, key string, start, stop int64, option ...ZRevRangeOption) (*Result, error)
	ZRank(ctx context.Context, key string, member any) (int64, error)
	ZRevRank(ctx context.Context, key string, member any) (int64, error)
	ZRem(ctx context.Context, key string, member any, members ...any) (int64, error)
	ZRemRangeByRank(ctx context.Context, key string, start, stop int64) (int64, error)
	ZRemRangeByScore(ctx context.Context, key string, min, max string) (int64, error)
	ZRemRangeByLex(ctx context.Context, key string, min, max string) (int64, error)
	ZLexCount(ctx context.Context, key, min, max string) (int64, error)
}

// IGroupGeneric 管理 Redis 通用命令。
type IGroupGeneric interface {
	Copy(ctx context.Context, source, destination string, option ...CopyOption) (int64, error)
	Exists(ctx context.Context, keys ...string) (int64, error)
	Type(ctx context.Context, key string) (string, error)
	Unlink(ctx context.Context, keys ...string) (int64, error)
	Rename(ctx context.Context, key, newKey string) error
	RenameNX(ctx context.Context, key, newKey string) (int64, error)
	Move(ctx context.Context, key string, db int) (int64, error)
	Del(ctx context.Context, keys ...string) (int64, error)
	RandomKey(ctx context.Context) (string, error)
	DBSize(ctx context.Context) (int64, error)
	Keys(ctx context.Context, pattern string) ([]string, error)
	Scan(ctx context.Context, cursor uint64, option ...ScanOption) (uint64, []string, error)
	FlushDB(ctx context.Context, option ...FlushOp) error
	FlushAll(ctx context.Context, option ...FlushOp) error
	Expire(ctx context.Context, key string, seconds int64, option ...ExpireOption) (int64, error)
	ExpireAt(ctx context.Context, key string, expireTime time.Time, option ...ExpireOption) (int64, error)
	ExpireTime(ctx context.Context, key string) (*Result, error)
	TTL(ctx context.Context, key string) (int64, error)
	Persist(ctx context.Context, key string) (int64, error)
	PExpire(ctx context.Context, key string, milliseconds int64, option ...ExpireOption) (int64, error)
	PExpireAt(ctx context.Context, key string, expireTime time.Time, option ...ExpireOption) (int64, error)
	PExpireTime(ctx context.Context, key string) (*Result, error)
	PTTL(ctx context.Context, key string) (int64, error)
}

// IGroupScript 管理 Redis 脚本命令。
type IGroupScript interface {
	Eval(ctx context.Context, script string, numKeys int64, keys []string, args []any) (*Result, error)
	EvalSha(ctx context.Context, sha1 string, numKeys int64, keys []string, args []any) (*Result, error)
	ScriptLoad(ctx context.Context, script string) (string, error)
	ScriptExists(ctx context.Context, sha1 string, sha1s ...string) (map[string]bool, error)
	ScriptFlush(ctx context.Context, option ...ScriptFlushOption) error
	ScriptKill(ctx context.Context) error
}

// GroupString 返回字符串命令组。
func (r *Redis) GroupString() IGroupString {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupString()
	}
	return &GroupString{redis: r}
}

// GroupHash 返回哈希命令组。
func (r *Redis) GroupHash() IGroupHash {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupHash()
	}
	return &GroupHash{redis: r}
}

// GroupList 返回列表命令组。
func (r *Redis) GroupList() IGroupList {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupList()
	}
	return &GroupList{redis: r}
}

// GroupSet 返回集合命令组。
func (r *Redis) GroupSet() IGroupSet {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupSet()
	}
	return &GroupSet{redis: r}
}

// GroupSortedSet 返回有序集合命令组。
func (r *Redis) GroupSortedSet() IGroupSortedSet {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupSortedSet()
	}
	return &GroupSortedSet{redis: r}
}

// GroupGeneric 返回通用命令组。
func (r *Redis) GroupGeneric() IGroupGeneric {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupGeneric()
	}
	return &GroupGeneric{redis: r}
}

// GroupScript 返回脚本命令组。
func (r *Redis) GroupScript() IGroupScript {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupScript()
	}
	return &GroupScript{redis: r}
}

// GroupPubSub 返回发布订阅命令组。
func (r *Redis) GroupPubSub() IGroupPubSub {
	if r != nil && r.adapter != nil {
		return r.adapter.GroupPubSub()
	}
	return &GroupPubSub{redis: r}
}

// int64Command 执行返回整数的命令。
func (r *Redis) int64Command(ctx context.Context, command string, args ...any) (int64, error) {
	reply, err := r.Do(ctx, command, args...)
	if err != nil {
		return 0, err
	}
	return reply.Int64(), nil
}

// float64Command 执行返回浮点数的命令。
func (r *Redis) float64Command(ctx context.Context, command string, args ...any) (float64, error) {
	reply, err := r.Do(ctx, command, args...)
	if err != nil {
		return 0, err
	}
	return reply.Float64(), nil
}

// stringCommand 执行返回字符串的命令。
func (r *Redis) stringCommand(ctx context.Context, command string, args ...any) (string, error) {
	reply, err := r.Do(ctx, command, args...)
	if err != nil {
		return "", err
	}
	return reply.String(), nil
}

// boolCommand 执行 OK/nil 语义的命令并转换为布尔值。
func (r *Redis) boolCommand(ctx context.Context, command string, args ...any) (bool, error) {
	reply, err := r.Do(ctx, command, args...)
	if err != nil {
		return false, err
	}
	return reply.String() == "OK", nil
}

// resultValues 把命令结果转换为 Result 切片。
func (r *Redis) resultValues(reply *Result, err error) ([]*Result, error) {
	if err != nil {
		return nil, err
	}
	return reply.Values(), nil
}
