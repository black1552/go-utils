package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// connPool 是 Redis 连接池。
type connPool struct {
	config    *Config
	available chan *Conn
	maxActive int
	resolver  *sentinelResolver
	total     atomic.Int64
	mu        sync.Mutex
	closed    atomic.Bool
}

// newConnPool 创建连接池。
func newConnPool(config *Config) *connPool {
	maxActive := config.MaxActive
	if maxActive <= 0 {
		maxActive = defaultPoolMaxActive
	}
	return &connPool{
		config:    config,
		available: make(chan *Conn, maxActive),
		maxActive: maxActive,
	}
}

// get 获取一个连接，必要时创建新连接。
func (p *connPool) get(ctx context.Context) (*Conn, error) {
	if p.closed.Load() {
		return nil, fmt.Errorf("Redis 客户端已关闭")
	}

	waitContext := ctx
	if p.config.WaitTimeout > 0 {
		var cancel context.CancelFunc
		waitContext, cancel = context.WithTimeout(ctx, p.config.WaitTimeout)
		defer cancel()
	}

	for {
		// 优先复用空闲连接。
		select {
		case conn := <-p.available:
			if conn.usable() {
				return conn, nil
			}
			conn.closeSocket()
			p.total.Add(-1)
			continue
		default:
		}

		// 未达到最大连接数时创建新连接。
		p.mu.Lock()
		if p.total.Load() < int64(p.maxActive) {
			p.total.Add(1)
			p.mu.Unlock()
			conn, err := p.dial(ctx)
			if err != nil {
				p.total.Add(-1)
				return nil, err
			}
			return conn, nil
		}
		p.mu.Unlock()

		// 达到上限，等待其它连接归还。
		select {
		case conn := <-p.available:
			if conn.usable() {
				return conn, nil
			}
			conn.closeSocket()
			p.total.Add(-1)
			continue
		case <-waitContext.Done():
			return nil, fmt.Errorf("获取 Redis 连接超时：%w", waitContext.Err())
		}
	}
}

// put 把连接放回空闲队列。
func (p *connPool) put(conn *Conn) {
	if conn == nil {
		return
	}
	if p.closed.Load() || !conn.usable() {
		conn.closeSocket()
		p.total.Add(-1)
		return
	}
	select {
	case p.available <- conn:
	default:
		conn.closeSocket()
		p.total.Add(-1)
	}
}

// close 关闭连接池并回收所有空闲连接。
func (p *connPool) close() {
	if !p.closed.CompareAndSwap(false, true) {
		return
	}
	for {
		select {
		case conn := <-p.available:
			conn.closeSocket()
			p.total.Add(-1)
		default:
			return
		}
	}
}

// releaseSlot 释放一个连接占用名额。
func (p *connPool) releaseSlot() {
	p.total.Add(-1)
}

// dial 创建一个新连接；哨兵模式下先解析主节点地址。
func (p *connPool) dial(ctx context.Context) (*Conn, error) {
	if p.resolver == nil {
		return p.dialAddresses(ctx, p.config.addresses())
	}

	address, err := p.resolver.masterAddress(ctx)
	if err != nil {
		return nil, err
	}
	conn, err := p.dialAddresses(ctx, []string{address})
	if err == nil {
		return conn, nil
	}

	// 主节点可能已切换，使缓存失效后重新解析一次。
	p.resolver.invalidate()
	address, resolveErr := p.resolver.masterAddress(ctx)
	if resolveErr != nil {
		return nil, err
	}
	return p.dialAddresses(ctx, []string{address})
}

// dialAddresses 按顺序尝试地址列表并创建连接。
func (p *connPool) dialAddresses(ctx context.Context, addresses []string) (*Conn, error) {
	var lastErr error
	for _, address := range addresses {
		dialer := &net.Dialer{Timeout: p.config.DialTimeout}
		rawConn, err := dialer.DialContext(ctx, "tcp", address)
		if err != nil {
			lastErr = err
			continue
		}

		if p.config.TLS {
			tlsConfig := p.config.TLSConfig
			if tlsConfig == nil {
				tlsConfig = &tls.Config{InsecureSkipVerify: p.config.TLSSkipVerify}
			}
			tlsConn := tls.Client(rawConn, tlsConfig)
			if err := tlsConn.HandshakeContext(ctx); err != nil {
				_ = rawConn.Close()
				lastErr = err
				continue
			}
			rawConn = tlsConn
		}

		conn := newConn(p, rawConn)
		if err := conn.initialize(ctx); err != nil {
			_ = rawConn.Close()
			lastErr = err
			continue
		}
		return conn, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("未配置 Redis 地址")
	}
	return nil, fmt.Errorf("连接 Redis 失败：%w", lastErr)
}

// usable 判断连接是否仍可用（未超过最大存活时间与空闲时间）。
func (c *Conn) usable() bool {
	now := time.Now()
	if c.config.MaxConnLifetime > 0 && now.Sub(c.created) > c.config.MaxConnLifetime {
		return false
	}
	if c.config.IdleTimeout > 0 && now.Sub(c.lastUsed) > c.config.IdleTimeout {
		return false
	}
	return !c.closed
}
