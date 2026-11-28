// Package udp 基于标准库实现 UDP 收发的便捷封装。
//
// 该包仅依赖标准库，提供一次性发送、监听接收以及双向通信等基础能力。
package udp

import (
	"fmt"
	"net"
	"time"
)

// DefaultReceiveTimeout 是 Receive 方法的默认读超时时间。
//
// 每次调用 Receive 都会重新设置读超时，避免永久阻塞。
const DefaultReceiveTimeout = 5 * time.Second

// maxDatagramSize 是单次接收使用的缓冲区大小（64KB）。
const maxDatagramSize = 64 * 1024

// Conn 表示一个已监听的 UDP 连接。
type Conn struct {
	// conn 底层 UDP 连接
	conn *net.UDPConn
	// receiveTimeout 单次接收的读超时时间
	receiveTimeout time.Duration
}

// Listen 监听指定地址并返回 UDP 连接。
//
// 地址格式为 "主机:端口"，端口为 0 时由系统自动分配。
//
// 示例：
//
//	conn, err := udp.Listen("127.0.0.1:0")
//	if err != nil {
//		panic(err)
//	}
//	defer conn.Close()
func Listen(address string) (*Conn, error) {
	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return nil, fmt.Errorf("解析本地地址 %q 失败：%w", address, err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return nil, fmt.Errorf("监听 UDP 地址 %q 失败：%w", address, err)
	}
	return &Conn{
		conn:           conn,
		receiveTimeout: DefaultReceiveTimeout,
	}, nil
}

// Send 向指定地址一次性发送 UDP 数据。
//
// 发送完成后立即关闭临时连接，适合无需接收响应的场景。
//
// 示例：
//
//	err := udp.Send("127.0.0.1:8888", []byte("hello"))
func Send(address string, data []byte) error {
	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return fmt.Errorf("解析目标地址 %q 失败：%w", address, err)
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("连接 UDP 地址 %q 失败：%w", address, err)
	}
	defer conn.Close()
	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("发送 UDP 数据到 %q 失败：%w", address, err)
	}
	return nil
}

// SendString 向指定地址一次性发送字符串。
//
// 示例：
//
//	err := udp.SendString("127.0.0.1:8888", "hello")
func SendString(address, s string) error {
	return Send(address, []byte(s))
}

// Receive 接收一个 UDP 数据报，最多返回 64KB 数据。
//
// 每次调用都会设置读超时（默认 5 秒，可通过 SetReceiveTimeout 调整），
// 超时后返回错误而不是永久阻塞。
//
// 示例：
//
//	data, addr, err := conn.Receive()
//	if err != nil {
//		panic(err)
//	}
//	fmt.Println(addr.String(), string(data))
func (c *Conn) Receive() ([]byte, *net.UDPAddr, error) {
	if err := c.conn.SetReadDeadline(time.Now().Add(c.receiveTimeout)); err != nil {
		return nil, nil, fmt.Errorf("设置 UDP 读超时失败：%w", err)
	}
	buffer := make([]byte, maxDatagramSize)
	n, addr, err := c.conn.ReadFromUDP(buffer)
	if err != nil {
		return nil, nil, fmt.Errorf("接收 UDP 数据失败：%w", err)
	}
	return buffer[:n], addr, nil
}

// SendTo 向指定地址发送 UDP 数据，复用当前监听的连接。
//
// 示例：
//
//	err := conn.SendTo("127.0.0.1:8888", []byte("hello"))
func (c *Conn) SendTo(address string, data []byte) error {
	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return fmt.Errorf("解析目标地址 %q 失败：%w", address, err)
	}
	if _, err := c.conn.WriteToUDP(data, addr); err != nil {
		return fmt.Errorf("发送 UDP 数据到 %q 失败：%w", address, err)
	}
	return nil
}

// SendStringTo 向指定地址发送字符串，复用当前监听的连接。
//
// 示例：
//
//	err := conn.SendStringTo("127.0.0.1:8888", "hello")
func (c *Conn) SendStringTo(address, s string) error {
	return c.SendTo(address, []byte(s))
}

// LocalAddr 返回本地监听的地址。
//
// 示例：
//
//	fmt.Println(conn.LocalAddr().String())
func (c *Conn) LocalAddr() net.Addr {
	return c.conn.LocalAddr()
}

// SetReceiveTimeout 设置每次接收的读超时时间。
//
// 传入小于等于 0 的值时恢复默认超时。
//
// 示例：
//
//	conn.SetReceiveTimeout(2 * time.Second)
func (c *Conn) SetReceiveTimeout(d time.Duration) {
	if d <= 0 {
		d = DefaultReceiveTimeout
	}
	c.receiveTimeout = d
}

// Close 关闭 UDP 连接。
//
// 示例：
//
//	err := conn.Close()
func (c *Conn) Close() error {
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("关闭 UDP 连接失败：%w", err)
	}
	return nil
}
