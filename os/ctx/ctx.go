// Package ctx 基于标准库 context 提供轻量级的上下文键值存取能力，
// 用于在请求链路中安全地传递请求级数据。
//
// 包内的值集合采用不可变设计：每次 Set 或 Remove 都会复制一份新的键值 map，
// 因此并发读取同一上下文时无需额外加锁，也不会出现数据竞争。
package ctx

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// contextKey 是 ctx 在 context.Context 中存储值的私有键类型，
// 使用独立类型可以避免与其它包写入的键发生冲突。
type contextKey struct{}

// values 是上下文中的不可变键值集合，任何写操作都会返回新的副本。
type values map[any]any

// New 创建一个空的上下文，等价于 context.Background()。
//
// 示例：
//
//	ctx := ctx.New()
func New() context.Context {
	return context.Background()
}

// Set 返回一个派生上下文，其中 key 对应的值被设置为 value。
//
// Set 不会修改原上下文：内部会先复制父上下文的键值集合，再写入新的键值对。
// 因此同一个父上下文可以安全地被多个 goroutine 并发派生，互不影响。
// 当 ctx 为 nil 时，按 context.Background() 处理。
//
// 示例：
//
//	ctx = ctx.Set(ctx, "uid", 1001)
func Set(ctx context.Context, key, value any) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	parent, _ := ctx.Value(contextKey{}).(values)
	next := make(values, len(parent)+1)
	for k, v := range parent {
		next[k] = v
	}
	next[key] = value
	return context.WithValue(ctx, contextKey{}, next)
}

// Get 返回上下文中 key 对应的值，键不存在时返回 nil。
//
// ctx 为 nil 时同样返回 nil，不会触发 panic。
//
// 示例：
//
//	uid := ctx.Get(ctx, "uid")
func Get(ctx context.Context, key any) any {
	if ctx == nil {
		return nil
	}
	values, _ := ctx.Value(contextKey{}).(values)
	if values == nil {
		return nil
	}
	return values[key]
}

// GetString 返回上下文中 key 对应值的字符串形式，键不存在时返回空字符串。
//
// 字符串类型直接返回；其它类型使用 fmt.Sprint 转换；值为 nil 时返回 ""。
//
// 示例：
//
//	name := ctx.GetString(ctx, "name")
func GetString(ctx context.Context, key any) string {
	value := Get(ctx, key)
	if value == nil {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprint(value)
}

// GetInt 返回上下文中 key 对应值的 int 形式，无法转换或键不存在时返回 0。
//
// 支持整型、浮点型、布尔型和字符串（含首尾空格）；布尔值 true 转换为 1，
// false 转换为 0；字符串无法解析时返回 0。
//
// 示例：
//
//	port := ctx.GetInt(ctx, "port")
func GetInt(ctx context.Context, key any) int {
	switch value := Get(ctx, key).(type) {
	case nil:
		return 0
	case int:
		return value
	case int8:
		return int(value)
	case int16:
		return int(value)
	case int32:
		return int(value)
	case int64:
		return int(value)
	case uint:
		return int(value)
	case uint8:
		return int(value)
	case uint16:
		return int(value)
	case uint32:
		return int(value)
	case uint64:
		return int(value)
	case float32:
		return int(value)
	case float64:
		return int(value)
	case bool:
		if value {
			return 1
		}
		return 0
	case string:
		number, err := strconv.Atoi(strings.TrimSpace(value))
		if err != nil {
			return 0
		}
		return number
	default:
		number, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(value)))
		if err != nil {
			return 0
		}
		return number
	}
}

// Remove 返回一个派生上下文，其中 key 对应的值被删除。
//
// Remove 与 Set 一样不会修改原上下文，内部会复制键值集合后删除指定键；
// 键不存在时返回的派生上下文与原上下文的值集合一致。ctx 为 nil 时按
// context.Background() 处理。
//
// 示例：
//
//	ctx = ctx.Remove(ctx, "uid")
func Remove(ctx context.Context, key any) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	parent, _ := ctx.Value(contextKey{}).(values)
	next := make(values, len(parent))
	for k, v := range parent {
		if k != key {
			next[k] = v
		}
	}
	return context.WithValue(ctx, contextKey{}, next)
}
