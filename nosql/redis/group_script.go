package redis

import "context"

// GroupScript 实现脚本命令组。
type GroupScript struct {
	redis *Redis
}

// Eval 执行 Lua 脚本。
func (g *GroupScript) Eval(ctx context.Context, script string, numKeys int64, keys []string, args []any) (*Result, error) {
	commandArgs := []any{script, numKeys}
	commandArgs = append(commandArgs, stringArgs(keys)...)
	commandArgs = append(commandArgs, args...)
	return g.redis.Do(ctx, "EVAL", commandArgs...)
}

// EvalSha 通过 SHA1 执行已缓存脚本。
func (g *GroupScript) EvalSha(ctx context.Context, sha1 string, numKeys int64, keys []string, args []any) (*Result, error) {
	commandArgs := []any{sha1, numKeys}
	commandArgs = append(commandArgs, stringArgs(keys)...)
	commandArgs = append(commandArgs, args...)
	return g.redis.Do(ctx, "EVALSHA", commandArgs...)
}

// ScriptLoad 加载脚本到缓存并返回 SHA1。
func (g *GroupScript) ScriptLoad(ctx context.Context, script string) (string, error) {
	return g.redis.stringCommand(ctx, "SCRIPT", "LOAD", script)
}

// ScriptExists 判断脚本是否已缓存。
func (g *GroupScript) ScriptExists(ctx context.Context, sha1 string, sha1s ...string) (map[string]bool, error) {
	args := append([]any{"EXISTS", sha1}, stringArgs(sha1s)...)
	reply, err := g.redis.Do(ctx, "SCRIPT", args...)
	if err != nil {
		return nil, err
	}
	values := reply.Values()
	all := append([]string{sha1}, sha1s...)
	result := make(map[string]bool, len(all))
	for index, sha := range all {
		result[sha] = index < len(values) && values[index].Int64() == 1
	}
	return result, nil
}

// ScriptFlush 清空脚本缓存。
func (g *GroupScript) ScriptFlush(ctx context.Context, option ...ScriptFlushOption) error {
	args := []any{"FLUSH"}
	if len(option) > 0 {
		opt := option[0]
		if opt.SYNC {
			args = append(args, "SYNC")
		}
		if opt.ASYNC {
			args = append(args, "ASYNC")
		}
	}
	_, err := g.redis.Do(ctx, "SCRIPT", args...)
	return err
}

// ScriptKill 终止正在执行的脚本。
func (g *GroupScript) ScriptKill(ctx context.Context) error {
	_, err := g.redis.Do(ctx, "SCRIPT", "KILL")
	return err
}
