package redis

import (
	"strconv"
	"time"
)

// TTLOption 是设置过期时间的通用选项。
type TTLOption struct {
	EX      *int64 // 秒级过期时间
	PX      *int64 // 毫秒级过期时间
	EXAT    *int64 // 秒级 Unix 过期时间戳
	PXAT    *int64 // 毫秒级 Unix 过期时间戳
	KeepTTL bool   // 保留原有 TTL
}

// SetOption 是 SET 命令的选项。
type SetOption struct {
	TTLOption
	NX  bool // 仅当 key 不存在时设置
	XX  bool // 仅当 key 存在时设置
	Get bool // 返回旧值
}

// GetEXOption 是 GETEX 命令的选项。
type GetEXOption struct {
	TTLOption
	Persist bool // 移除 TTL
}

// CopyOption 是 COPY 命令的选项。
type CopyOption struct {
	DB      int  // 目标数据库编号
	REPLACE bool // 覆盖目标 key
}

// FlushOp 是 FLUSHDB/FLUSHALL 的刷新方式。
type FlushOp string

const (
	FlushAsync FlushOp = "ASYNC" // 异步刷新
	FlushSync  FlushOp = "SYNC"  // 同步刷新
)

// ExpireOption 是 EXPIRE 系列命令的选项。
type ExpireOption struct {
	NX bool // 仅当 key 没有过期时间时设置
	XX bool // 仅当 key 已存在过期时间时设置
	GT bool // 仅当新过期时间更大时设置
	LT bool // 仅当新过期时间更小时设置
}

// ScanOption 是 SCAN 命令的选项。
type ScanOption struct {
	Match string // 匹配模式
	Count int    // 建议返回数量
	Type  string // 按类型过滤
}

// LInsertOp 是 LINSERT 的插入方向。
type LInsertOp string

const (
	LInsertBefore LInsertOp = "BEFORE" // 在 pivot 之前插入
	LInsertAfter  LInsertOp = "AFTER"  // 在 pivot 之后插入
)

// ZAddOption 是 ZADD 命令的选项。
type ZAddOption struct {
	XX   bool // 仅更新已存在的成员
	NX   bool // 仅添加新成员
	LT   bool // 仅在新分数更小时更新
	GT   bool // 仅在新分数更大时更新
	CH   bool // 返回发生变化的成员数
	INCR bool // 自增模式
}

// ZAddMember 是 ZADD 的成员与分数。
type ZAddMember struct {
	Score  float64
	Member any
}

// ZRangeOption 是 ZRANGE 命令的选项。
type ZRangeOption struct {
	ByScore    bool
	ByLex      bool
	Rev        bool
	Limit      *ZRangeOptionLimit
	WithScores bool
}

// ZRangeOptionLimit 是 ZRANGE 的 LIMIT 参数。
type ZRangeOptionLimit struct {
	Offset *int
	Count  *int
}

// ZRevRangeOption 是 ZREVRANGE 命令的选项。
type ZRevRangeOption struct {
	WithScores bool
}

// ScriptFlushOption 是 SCRIPT FLUSH 的选项。
type ScriptFlushOption struct {
	SYNC  bool
	ASYNC bool
}

// appendTTL 追加 TTL 相关参数。
func appendTTL(args []any, ttl TTLOption) []any {
	switch {
	case ttl.EX != nil:
		args = append(args, "EX", *ttl.EX)
	case ttl.PX != nil:
		args = append(args, "PX", *ttl.PX)
	case ttl.EXAT != nil:
		args = append(args, "EXAT", *ttl.EXAT)
	case ttl.PXAT != nil:
		args = append(args, "PXAT", *ttl.PXAT)
	case ttl.KeepTTL:
		args = append(args, "KEEPTTL")
	}
	return args
}

// appendExpireOptions 追加 EXPIRE 选项。
func appendExpireOptions(args []any, option ...ExpireOption) []any {
	if len(option) == 0 {
		return args
	}
	opt := option[0]
	if opt.NX {
		args = append(args, "NX")
	}
	if opt.XX {
		args = append(args, "XX")
	}
	if opt.GT {
		args = append(args, "GT")
	}
	if opt.LT {
		args = append(args, "LT")
	}
	return args
}

// appendZAddOptions 追加 ZADD 选项。
func appendZAddOptions(args []any, option *ZAddOption) []any {
	if option == nil {
		return args
	}
	if option.NX {
		args = append(args, "NX")
	}
	if option.XX {
		args = append(args, "XX")
	}
	if option.GT {
		args = append(args, "GT")
	}
	if option.LT {
		args = append(args, "LT")
	}
	if option.CH {
		args = append(args, "CH")
	}
	if option.INCR {
		args = append(args, "INCR")
	}
	return args
}

// appendZRangeOptions 追加 ZRANGE 选项。
func appendZRangeOptions(args []any, option ...ZRangeOption) []any {
	if len(option) == 0 {
		return args
	}
	opt := option[0]
	if opt.ByScore {
		args = append(args, "BYSCORE")
	}
	if opt.ByLex {
		args = append(args, "BYLEX")
	}
	if opt.Rev {
		args = append(args, "REV")
	}
	if opt.Limit != nil {
		offset := 0
		count := 0
		if opt.Limit.Offset != nil {
			offset = *opt.Limit.Offset
		}
		if opt.Limit.Count != nil {
			count = *opt.Limit.Count
		}
		args = append(args, "LIMIT", offset, count)
	}
	if opt.WithScores {
		args = append(args, "WITHSCORES")
	}
	return args
}

// appendScanOptions 追加 SCAN 选项。
func appendScanOptions(args []any, option ...ScanOption) []any {
	if len(option) == 0 {
		return args
	}
	opt := option[0]
	if opt.Match != "" {
		args = append(args, "MATCH", opt.Match)
	}
	if opt.Count > 0 {
		args = append(args, "COUNT", opt.Count)
	}
	if opt.Type != "" {
		args = append(args, "TYPE", opt.Type)
	}
	return args
}

// formatFloat 格式化浮点数，避免科学计数法。
func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// formatTimeUnix 返回秒级 Unix 时间戳。
func formatTimeUnix(value time.Time) int64 {
	return value.Unix()
}

// formatTimeUnixMilli 返回毫秒级 Unix 时间戳。
func formatTimeUnixMilli(value time.Time) int64 {
	return value.UnixMilli()
}
