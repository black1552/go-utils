package redis

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Redis 是 Redis 客户端。
type Redis struct {
	config  *Config
	pool    *connPool
	cluster *clusterClient
	adapter Adapter
	closed  atomic.Bool
}

// New 创建 Redis 客户端。
//
// 未传入配置时使用全局默认分组配置（SetConfig 设置）；配置不存在时返回错误。
//
// 示例：
//
//	client, err := redis.New(&redis.Config{Address: "127.0.0.1:6379"})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer client.Close(context.Background())
func New(config ...*Config) (*Redis, error) {
	var cfg *Config
	if len(config) > 0 && config[0] != nil {
		cfg = config[0]
	} else {
		registered, ok := GetConfig()
		if !ok || registered == nil || registered.Address == "" {
			return nil, fmt.Errorf("未找到 Redis 配置，请先调用 SetConfig 或传入配置")
		}
		cfg = registered
	}
	if function := currentAdapterFunc(); function != nil {
		return NewWithAdapter(function(cfg))
	}
	return NewWithConfig(cfg)
}

// NewWithConfig 使用指定配置创建 Redis 客户端。
//
// 示例：
//
//	client, err := redis.NewWithConfig(&redis.Config{Address: "127.0.0.1:6379", Db: 1})
func NewWithConfig(config *Config) (*Redis, error) {
	if config == nil {
		return nil, fmt.Errorf("Redis 配置不能为空")
	}
	if len(config.addresses()) == 0 {
		return nil, fmt.Errorf("Redis 地址不能为空")
	}
	cfg := fillDefaultConfig(config)
	if cfg.Cluster {
		cluster, err := newClusterClient(cfg)
		if err != nil {
			return nil, err
		}
		return &Redis{
			config:  cfg,
			cluster: cluster,
		}, nil
	}

	pool := newConnPool(cfg)
	if cfg.MasterName != "" {
		resolver, err := newSentinelResolver(cfg)
		if err != nil {
			return nil, err
		}
		pool.resolver = resolver
	}
	return &Redis{
		config: cfg,
		pool:   pool,
	}, nil
}

// Do 发送命令并返回结果。
//
// 复杂类型参数（struct/map/slice）会先经 json.Marshal 序列化。
//
// 示例：
//
//	reply, err := client.Do(context.Background(), "SET", "name", "张三")
//	fmt.Println(reply.String()) // OK
func (r *Redis) Do(ctx context.Context, command string, args ...any) (*Result, error) {
	if r == nil {
		return nil, fmt.Errorf("Redis 客户端为 nil")
	}
	if r.closed.Load() {
		return nil, fmt.Errorf("Redis 客户端已关闭")
	}
	if r.adapter != nil {
		return r.adapter.Do(ctx, command, args...)
	}
	if r.cluster != nil {
		return r.cluster.do(ctx, command, args...)
	}
	conn, err := r.pool.get(ctx)
	if err != nil {
		return nil, err
	}
	defer r.pool.put(conn)
	return conn.do(ctx, command, args...)
}

// Conn 获取一个独占连接，用于连续操作或发布订阅。
//
// 使用完毕后必须调用 Close 归还连接。
//
// 示例：
//
//	conn, err := client.Conn(context.Background())
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer conn.Close(context.Background())
func (r *Redis) Conn(ctx context.Context) (*Conn, error) {
	if r == nil {
		return nil, fmt.Errorf("Redis 客户端为 nil")
	}
	if r.closed.Load() {
		return nil, fmt.Errorf("Redis 客户端已关闭")
	}
	if r.adapter != nil {
		return r.adapter.Conn(ctx)
	}
	if r.cluster != nil {
		return nil, fmt.Errorf("Redis 集群模式不支持独占连接")
	}
	conn, err := r.pool.get(ctx)
	if err != nil {
		return nil, err
	}
	conn.pool = r.pool
	conn.release = r.pool.put
	return conn, nil
}

// Close 关闭客户端及连接池。
//
// 示例：
//
//	_ = client.Close(context.Background())
func (r *Redis) Close(ctx context.Context) error {
	if r == nil {
		return nil
	}
	if r.adapter != nil {
		if r.closed.CompareAndSwap(false, true) {
			return r.adapter.Close(ctx)
		}
		return nil
	}
	if r.closed.CompareAndSwap(false, true) {
		if r.cluster != nil {
			r.cluster.close()
		} else {
			r.pool.close()
		}
	}
	return nil
}

// MustDo 与 Do 相同，但发生错误时 panic。
//
// 示例：
//
//	reply := client.MustDo(context.Background(), "PING")
func (r *Redis) MustDo(ctx context.Context, command string, args ...any) *Result {
	result, err := r.Do(ctx, command, args...)
	if err != nil {
		panic(err)
	}
	return result
}

// MustConn 与 Conn 相同，但发生错误时 panic。
//
// 示例：
//
//	conn := client.MustConn(context.Background())
func (r *Redis) MustConn(ctx context.Context) *Conn {
	conn, err := r.Conn(ctx)
	if err != nil {
		panic(err)
	}
	return conn
}

// Ping 检查 Redis 连接是否可用。
//
// 示例：
//
//	if err := client.Ping(context.Background()); err != nil {
//		log.Println(err)
//	}
func (r *Redis) Ping(ctx context.Context) error {
	_, err := r.Do(ctx, "PING")
	return err
}

// Publish 向指定频道发布消息，返回收到消息的订阅者数量。
//
// 示例：
//
//	count, err := client.Publish(context.Background(), "news", "hello")
func (r *Redis) Publish(ctx context.Context, channel string, message any) (int64, error) {
	reply, err := r.Do(ctx, "PUBLISH", channel, message)
	if err != nil {
		return 0, err
	}
	return reply.Int64(), nil
}

// Subscribe 订阅一个或多个频道，返回独占连接与订阅信息。
//
// 连接用于调用 ReceiveMessage，使用完毕后必须 Close。
//
// 示例：
//
//	conn, subscriptions, err := client.Subscribe(context.Background(), "news")
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer conn.Close(context.Background())
//	for {
//		message, err := conn.ReceiveMessage(context.Background())
//		if err != nil {
//			log.Println(err)
//			return
//		}
//		fmt.Println(message.Channel, message.Payload)
//	}
func (r *Redis) Subscribe(ctx context.Context, channel string, channels ...string) (*Conn, []*Subscription, error) {
	if r.cluster != nil {
		node, err := r.cluster.anyNode()
		if err != nil {
			return nil, nil, err
		}
		return node.Subscribe(ctx, channel, channels...)
	}
	conn, err := r.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	subscriptions, err := conn.Subscribe(ctx, channel, channels...)
	if err != nil {
		_ = conn.Close(ctx)
		return nil, nil, err
	}
	return conn, subscriptions, nil
}

// PSubscribe 按模式订阅一个或多个频道，返回独占连接与订阅信息。
//
// 示例：
//
//	conn, subscriptions, err := client.PSubscribe(context.Background(), "news.*")
func (r *Redis) PSubscribe(ctx context.Context, pattern string, patterns ...string) (*Conn, []*Subscription, error) {
	if r.cluster != nil {
		node, err := r.cluster.anyNode()
		if err != nil {
			return nil, nil, err
		}
		return node.PSubscribe(ctx, pattern, patterns...)
	}
	conn, err := r.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	subscriptions, err := conn.PSubscribe(ctx, pattern, patterns...)
	if err != nil {
		_ = conn.Close(ctx)
		return nil, nil, err
	}
	return conn, subscriptions, nil
}

// Conn 是 Redis 独占连接。
type Conn struct {
	pool     *connPool
	raw      net.Conn
	reader   *bufio.Reader
	writer   *bufio.Writer
	config   *Config
	created  time.Time
	lastUsed time.Time
	release  func(*Conn)

	mu     sync.Mutex
	closed bool
	pubsub bool
}

// newConn 创建连接包装对象。
func newConn(pool *connPool, raw net.Conn) *Conn {
	now := time.Now()
	return &Conn{
		pool:     pool,
		raw:      raw,
		reader:   bufio.NewReaderSize(raw, 32*1024),
		writer:   bufio.NewWriterSize(raw, 32*1024),
		config:   pool.config,
		created:  now,
		lastUsed: now,
	}
}

// initialize 在连接建立后执行 HELLO/AUTH/SELECT/READONLY。
func (c *Conn) initialize(ctx context.Context) error {
	if c.config.Protocol == 3 {
		args := []any{3}
		if c.config.Pass != "" {
			user := c.config.User
			if user == "" {
				user = "default"
			}
			args = append(args, "AUTH", user, c.config.Pass)
		}
		if _, err := c.do(ctx, "HELLO", args...); err == nil {
			if c.config.Db != 0 {
				if _, err := c.do(ctx, "SELECT", c.config.Db); err != nil {
					return fmt.Errorf("Redis SELECT 失败：%w", err)
				}
			}
			if c.config.SlaveOnly {
				if _, err := c.do(ctx, "READONLY"); err != nil {
					return fmt.Errorf("Redis READONLY 失败：%w", err)
				}
			}
			return nil
		}
	}

	if c.config.Pass != "" {
		args := []any{c.config.Pass}
		if c.config.User != "" {
			args = []any{c.config.User, c.config.Pass}
		}
		if _, err := c.do(ctx, "AUTH", args...); err != nil {
			return fmt.Errorf("Redis AUTH 失败：%w", err)
		}
	}
	if c.config.Db != 0 {
		if _, err := c.do(ctx, "SELECT", c.config.Db); err != nil {
			return fmt.Errorf("Redis SELECT 失败：%w", err)
		}
	}
	if c.config.SlaveOnly {
		if _, err := c.do(ctx, "READONLY"); err != nil {
			return fmt.Errorf("Redis READONLY 失败：%w", err)
		}
	}
	return nil
}

// Do 在当前连接上执行命令。
//
// 示例：
//
//	reply, err := conn.Do(context.Background(), "PING")
func (c *Conn) Do(ctx context.Context, command string, args ...any) (*Result, error) {
	return c.do(ctx, command, args...)
}

// do 是 Do 的内部实现。
func (c *Conn) do(ctx context.Context, command string, args ...any) (*Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, fmt.Errorf("Redis 连接已关闭")
	}

	if err := c.raw.SetWriteDeadline(c.deadline(ctx, c.config.WriteTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 写超时失败：%w", err)
	}
	if err := writeCommand(c.writer, command, args); err != nil {
		return nil, fmt.Errorf("写入 Redis 命令失败：%w", err)
	}
	if err := c.writer.Flush(); err != nil {
		return nil, fmt.Errorf("发送 Redis 命令失败：%w", err)
	}

	if err := c.raw.SetReadDeadline(c.deadline(ctx, c.config.ReadTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 读超时失败：%w", err)
	}
	reply, err := readReply(c.reader)
	c.lastUsed = time.Now()
	if err != nil {
		return nil, err
	}
	if redisErr, ok := reply.(RedisError); ok {
		return nil, redisErr
	}
	return newResult(reply), nil
}

// Receive 读取一条服务端主动推送的回复（用于发布订阅）。
//
// 示例：
//
//	message, err := conn.Receive(context.Background())
func (c *Conn) Receive(ctx context.Context) (*Result, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, fmt.Errorf("Redis 连接已关闭")
	}
	if err := c.raw.SetReadDeadline(c.deadline(ctx, c.config.ReadTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 读超时失败：%w", err)
	}
	reply, err := readReply(c.reader)
	c.lastUsed = time.Now()
	if err != nil {
		return nil, err
	}
	if redisErr, ok := reply.(RedisError); ok {
		return nil, redisErr
	}
	return newResult(reply), nil
}

// Subscribe 订阅一个或多个频道。
//
// 示例：
//
//	subscriptions, err := conn.Subscribe(context.Background(), "news")
func (c *Conn) Subscribe(ctx context.Context, channel string, channels ...string) ([]*Subscription, error) {
	args := make([]any, 0, 1+len(channels))
	args = append(args, channel)
	for _, item := range channels {
		args = append(args, item)
	}
	return c.subscribe(ctx, "SUBSCRIBE", args)
}

// PSubscribe 按模式订阅一个或多个频道。
//
// 示例：
//
//	subscriptions, err := conn.PSubscribe(context.Background(), "news.*")
func (c *Conn) PSubscribe(ctx context.Context, pattern string, patterns ...string) ([]*Subscription, error) {
	args := make([]any, 0, 1+len(patterns))
	args = append(args, pattern)
	for _, item := range patterns {
		args = append(args, item)
	}
	return c.subscribe(ctx, "PSUBSCRIBE", args)
}

// subscribe 执行订阅命令并读取全部确认回复。
func (c *Conn) subscribe(ctx context.Context, command string, args []any) ([]*Subscription, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, fmt.Errorf("Redis 连接已关闭")
	}
	c.pubsub = true

	if err := c.raw.SetWriteDeadline(c.deadline(ctx, c.config.WriteTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 写超时失败：%w", err)
	}
	if err := writeCommand(c.writer, command, args); err != nil {
		return nil, fmt.Errorf("写入 Redis 订阅命令失败：%w", err)
	}
	if err := c.writer.Flush(); err != nil {
		return nil, fmt.Errorf("发送 Redis 订阅命令失败：%w", err)
	}
	if err := c.raw.SetReadDeadline(c.deadline(ctx, c.config.ReadTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 读超时失败：%w", err)
	}

	subscriptions := make([]*Subscription, 0, len(args))
	for i := 0; i < len(args); i++ {
		reply, err := readReply(c.reader)
		if err != nil {
			return nil, err
		}
		subscription, err := parseSubscription(reply)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, subscription)
	}
	c.lastUsed = time.Now()
	return subscriptions, nil
}

// ReceiveMessage 接收一条订阅消息。
//
// 示例：
//
//	message, err := conn.ReceiveMessage(context.Background())
//	fmt.Println(message.Channel, message.Payload)
func (c *Conn) ReceiveMessage(ctx context.Context) (*Message, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil, fmt.Errorf("Redis 连接已关闭")
	}
	if err := c.raw.SetReadDeadline(c.deadline(ctx, c.config.ReadTimeout)); err != nil {
		return nil, fmt.Errorf("设置 Redis 读超时失败：%w", err)
	}

	for {
		reply, err := readReply(c.reader)
		if err != nil {
			return nil, err
		}
		c.lastUsed = time.Now()
		values, ok := reply.([]any)
		if !ok || len(values) < 3 {
			continue
		}
		kind, _ := values[0].(string)
		switch kind {
		case "message":
			payload := valueString(values[2])
			return &Message{
				Channel:      valueString(values[1]),
				Payload:      payload,
				PayloadSlice: []string{payload},
			}, nil
		case "pmessage":
			if len(values) < 4 {
				continue
			}
			payload := valueString(values[3])
			return &Message{
				Pattern:      valueString(values[1]),
				Channel:      valueString(values[2]),
				Payload:      payload,
				PayloadSlice: []string{payload},
			}, nil
		default:
			continue
		}
	}
}

// Close 关闭连接；普通连接会归还连接池，订阅连接会直接关闭。
//
// 示例：
//
//	_ = conn.Close(context.Background())
func (c *Conn) Close(ctx context.Context) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	release := c.release
	pubsub := c.pubsub
	c.mu.Unlock()

	if release != nil && !pubsub {
		release(c)
		return nil
	}
	c.closeSocket()
	if c.pool != nil {
		c.pool.releaseSlot()
	}
	return nil
}

// closeSocket 关闭底层连接。
func (c *Conn) closeSocket() {
	_ = c.raw.Close()
}

// deadline 计算读写超时时间，优先使用更早的上下文截止时间。
func (c *Conn) deadline(ctx context.Context, timeout time.Duration) time.Time {
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	if contextDeadline, ok := ctx.Deadline(); ok {
		if deadline.IsZero() || contextDeadline.Before(deadline) {
			deadline = contextDeadline
		}
	}
	return deadline
}

// parseSubscription 解析订阅确认回复。
func parseSubscription(reply any) (*Subscription, error) {
	values, ok := reply.([]any)
	if !ok || len(values) < 3 {
		return nil, fmt.Errorf("无效的 Redis 订阅回复：%v", reply)
	}
	return &Subscription{
		Kind:    valueString(values[0]),
		Channel: valueString(values[1]),
		Count:   int(valueInt64(values[2])),
	}, nil
}

// valueString 把回复值转换为字符串。
func valueString(value any) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	if err, ok := value.(RedisError); ok {
		return err.Error()
	}
	return fmt.Sprint(value)
}

// valueInt64 把回复值转换为 int64。
func valueInt64(value any) int64 {
	if number, ok := value.(int64); ok {
		return number
	}
	return 0
}
