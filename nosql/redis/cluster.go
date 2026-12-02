package redis

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// clusterSlots 是 Redis Cluster 的槽位总数。
const clusterSlots = 16384

// clusterClient 是 Redis 集群客户端，负责槽位路由与重定向处理。
type clusterClient struct {
	config     *Config
	slots      [clusterSlots]string
	replicas   [clusterSlots]string
	replicaSet map[string]bool
	nodes      map[string]*Redis
	mu         sync.RWMutex
	closed     atomic.Bool
}

// newClusterClient 创建集群客户端。
func newClusterClient(config *Config) (*clusterClient, error) {
	client := &clusterClient{
		config:     config,
		nodes:      make(map[string]*Redis),
		replicaSet: make(map[string]bool),
	}
	if err := client.refresh(context.Background()); err != nil {
		return nil, err
	}
	return client, nil
}

// do 按 key 路由命令到对应节点，并处理 MOVED/ASK 重定向。
func (c *clusterClient) do(ctx context.Context, command string, args ...any) (*Result, error) {
	if c.closed.Load() {
		return nil, fmt.Errorf("Redis 集群客户端已关闭")
	}

	key, err := clusterCommandKey(command, args)
	if err != nil {
		return nil, err
	}
	slot := 0
	if key != "" {
		slot = keySlot(key)
	}

	address := c.slotAddress(slot)
	if c.config.SlaveOnly && isReadCommand(command) {
		if replica := c.replicaAddress(slot); replica != "" {
			address = replica
		}
	}
	if address == "" {
		if err := c.refresh(ctx); err != nil {
			return nil, err
		}
		address = c.slotAddress(slot)
	}
	if address == "" {
		address = c.firstAddress()
	}

	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		node, err := c.node(address)
		if err != nil {
			lastErr = err
			break
		}

		reply, err := node.Do(ctx, command, args...)
		if err == nil {
			return reply, nil
		}
		lastErr = err

		kind, redirectSlot, target, ok := parseClusterRedirect(err.Error())
		if ok {
			switch kind {
			case "MOVED":
				c.setSlot(redirectSlot, target)
				address = target
				continue
			case "ASK":
				redirectNode, nodeErr := c.node(target)
				if nodeErr != nil {
					lastErr = nodeErr
					break
				}
				if _, askingErr := redirectNode.Do(ctx, "ASKING"); askingErr != nil {
					lastErr = askingErr
					break
				}
				reply, askErr := redirectNode.Do(ctx, command, args...)
				if askErr == nil {
					return reply, nil
				}
				lastErr = askErr
			}
		}

		// 连接错误或其它错误时刷新槽位并重试。
		if refreshErr := c.refresh(ctx); refreshErr != nil {
			return nil, lastErr
		}
		next := c.slotAddress(slot)
		if next == "" || next == address {
			next = c.firstAddress()
		}
		if next == "" {
			break
		}
		address = next
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("Redis 集群命令执行失败")
	}
	return nil, lastErr
}

// refresh 从任意种子节点拉取 CLUSTER SLOTS 并更新槽位映射。
func (c *clusterClient) refresh(ctx context.Context) error {
	var lastErr error
	for _, seed := range c.config.addresses() {
		node, err := c.node(seed)
		if err != nil {
			lastErr = err
			continue
		}
		reply, err := node.Do(ctx, "CLUSTER", "SLOTS")
		if err != nil {
			lastErr = err
			continue
		}
		c.applySlots(reply, seed)
		return nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("没有可用的 Redis 集群种子节点")
	}
	return fmt.Errorf("刷新 Redis 集群槽位失败：%w", lastErr)
}

// applySlots 解析 CLUSTER SLOTS 回复。
func (c *clusterClient) applySlots(reply *Result, seed string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, item := range reply.Values() {
		parts := item.Values()
		if len(parts) < 3 {
			continue
		}
		start := int(parts[0].Int64())
		end := int(parts[1].Int64())
		master := parts[2].Values()
		if len(master) < 2 {
			continue
		}
		host := master[0].String()
		port := master[1].String()
		if host == "" {
			if seedHost, _, err := net.SplitHostPort(seed); err == nil {
				host = seedHost
			}
		}
		address := net.JoinHostPort(host, port)
		replicaAddress := ""
		if len(parts) > 3 {
			if replica := parts[3].Values(); len(replica) >= 2 {
				replicaHost := replica[0].String()
				replicaPort := replica[1].String()
				if replicaHost == "" {
					if seedHost, _, err := net.SplitHostPort(seed); err == nil {
						replicaHost = seedHost
					}
				}
				replicaAddress = net.JoinHostPort(replicaHost, replicaPort)
				c.replicaSet[replicaAddress] = true
			}
		}
		if start < 0 {
			start = 0
		}
		if end >= clusterSlots {
			end = clusterSlots - 1
		}
		for slot := start; slot <= end; slot++ {
			c.slots[slot] = address
			c.replicas[slot] = replicaAddress
		}
	}
}

// node 获取指定地址的节点客户端，不存在时创建。
func (c *clusterClient) node(address string) (*Redis, error) {
	c.mu.RLock()
	if node, ok := c.nodes[address]; ok {
		c.mu.RUnlock()
		return node, nil
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()
	if node, ok := c.nodes[address]; ok {
		return node, nil
	}

	config := *c.config
	config.Cluster = false
	config.MasterName = ""
	config.Address = address
	config.TLS = c.config.TLS
	config.TLSConfig = c.config.TLSConfig
	config.SlaveOnly = c.config.SlaveOnly && c.replicaSet[address]
	node, err := NewWithConfig(&config)
	if err != nil {
		return nil, err
	}
	c.nodes[address] = node
	return node, nil
}

// slotAddress 返回槽位对应的节点地址。
func (c *clusterClient) slotAddress(slot int) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if slot < 0 || slot >= clusterSlots {
		return ""
	}
	return c.slots[slot]
}

// setSlot 更新单个槽位的节点地址。
func (c *clusterClient) setSlot(slot int, address string) {
	if slot < 0 || slot >= clusterSlots {
		return
	}
	c.mu.Lock()
	c.slots[slot] = address
	c.mu.Unlock()
}

// firstAddress 返回任意一个已发现的节点地址。
func (c *clusterClient) firstAddress() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, address := range c.slots {
		if address != "" {
			return address
		}
	}
	return ""
}

// anyNode 返回任意一个可用的集群节点客户端。
func (c *clusterClient) anyNode() (*Redis, error) {
	address := c.firstAddress()
	if address == "" {
		if err := c.refresh(context.Background()); err != nil {
			return nil, err
		}
		address = c.firstAddress()
	}
	if address == "" {
		return nil, fmt.Errorf("没有可用的 Redis 集群节点")
	}
	return c.node(address)
}

// close 关闭集群客户端及所有节点连接。
func (c *clusterClient) close() {
	if !c.closed.CompareAndSwap(false, true) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, node := range c.nodes {
		_ = node.Close(context.Background())
	}
	c.nodes = make(map[string]*Redis)
}

// replicaAddress 返回槽位对应的从节点地址。
func (c *clusterClient) replicaAddress(slot int) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if slot < 0 || slot >= clusterSlots {
		return ""
	}
	return c.replicas[slot]
}

// isReadCommand 判断命令是否为只读命令（用于 SlaveOnly 路由）。
func isReadCommand(command string) bool {
	switch strings.ToUpper(command) {
	case "GET", "MGET", "STRLEN", "GETRANGE", "GETDEL", "GETEX", "GETSET",
		"HGET", "HMGET", "HGETALL", "HKEYS", "HVALS", "HLEN", "HSTRLEN", "HEXISTS",
		"LRANGE", "LLEN", "LINDEX", "LPOS",
		"SMEMBERS", "SISMEMBER", "SCARD", "SMISMEMBER", "SINTER", "SUNION", "SDIFF", "SRANDMEMBER",
		"ZRANGE", "ZREVRANGE", "ZRANGEBYSCORE", "ZREVRANGEBYSCORE", "ZSCORE",
		"ZCARD", "ZCOUNT", "ZRANK", "ZREVRANK", "ZLEXCOUNT",
		"EXISTS", "TYPE", "TTL", "PTTL", "EXPIRETIME", "PEXPIRETIME",
		"KEYS", "SCAN", "DBSIZE", "RANDOMKEY", "GEOPOS", "GEODIST", "GEOSEARCH",
		"XRANGE", "XREVRANGE", "XLEN", "PING":
		return true
	default:
		return false
	}
}

// parseClusterRedirect 解析 MOVED/ASK 重定向信息。
func parseClusterRedirect(message string) (kind string, slot int, address string, ok bool) {
	parts := strings.Fields(message)
	if len(parts) != 3 {
		return "", 0, "", false
	}
	switch strings.ToUpper(parts[0]) {
	case "MOVED", "ASK":
		kind = strings.ToUpper(parts[0])
	default:
		return "", 0, "", false
	}
	parsedSlot, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", 0, "", false
	}
	return kind, parsedSlot, parts[2], true
}

// clusterCommandKey 返回命令涉及的 key，无法判断或无 key 时返回空字符串。
func clusterCommandKey(command string, args []any) (string, error) {
	cmd := strings.ToUpper(command)
	switch cmd {
	case "PING", "INFO", "TIME", "DBSIZE", "FLUSHDB", "FLUSHALL", "SCRIPT", "CLUSTER",
		"CONFIG", "COMMAND", "CLIENT", "SLOWLOG", "LASTSAVE", "BGSAVE", "SAVE",
		"AUTH", "SELECT", "HELLO", "QUIT", "ASKING", "READONLY", "READWRITE":
		return "", nil
	case "EVAL", "EVALSHA":
		if len(args) >= 3 {
			key, err := clusterArgKey(args[2])
			return key, err
		}
		return "", nil
	case "MSET", "MSETNX":
		if len(args) >= 1 {
			return clusterArgKey(args[0])
		}
		return "", nil
	case "XREAD", "XREADGROUP":
		if len(args) >= 1 {
			return clusterArgKey(args[len(args)-1])
		}
		return "", nil
	}
	if len(args) > 0 {
		return clusterArgKey(args[0])
	}
	return "", nil
}

// clusterArgKey 把命令参数转换为 key 字符串。
func clusterArgKey(arg any) (string, error) {
	key, err := argToString(arg)
	if err != nil {
		return "", fmt.Errorf("解析 Redis 集群 key 失败：%w", err)
	}
	return key, nil
}

// keySlot 计算 key 对应的哈希槽。
func keySlot(key string) int {
	return int(crc16([]byte(hashTag(key))) % clusterSlots)
}

// hashTag 提取 key 中的哈希标签（{...} 内容）。
func hashTag(key string) string {
	start := strings.IndexByte(key, '{')
	if start < 0 {
		return key
	}
	end := strings.IndexByte(key[start+1:], '}')
	if end <= 0 {
		return key
	}
	return key[start+1 : start+1+end]
}

// crc16 计算 CRC16（XMODEM）校验值，用于 Redis Cluster 槽位。
func crc16(data []byte) uint16 {
	var crc uint16
	for _, value := range data {
		crc ^= uint16(value) << 8
		for bit := 0; bit < 8; bit++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return crc
}
