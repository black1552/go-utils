package udp

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// TestListenAndLocalAddr 验证监听后能获取本地地址。
func TestListenAndLocalAddr(t *testing.T) {
	conn, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	defer conn.Close()

	addr := conn.LocalAddr()
	if addr == nil {
		t.Fatal("本地地址为空")
	}
	if !strings.HasPrefix(addr.String(), "127.0.0.1:") {
		t.Fatalf("本地地址不符合预期：%s", addr.String())
	}
	if strings.HasSuffix(addr.String(), ":0") {
		t.Fatalf("本地端口未被系统分配：%s", addr.String())
	}
}

// TestSendReceiveRoundTrip 验证两个连接之间的双向收发。
func TestSendReceiveRoundTrip(t *testing.T) {
	server, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听服务端失败：%v", err)
	}
	defer server.Close()

	client, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听客户端失败：%v", err)
	}
	defer client.Close()

	if err := client.SendStringTo(server.LocalAddr().String(), "ping"); err != nil {
		t.Fatalf("客户端发送失败：%v", err)
	}

	data, from, err := server.Receive()
	if err != nil {
		t.Fatalf("服务端接收失败：%v", err)
	}
	if string(data) != "ping" {
		t.Fatalf("接收内容不符合预期：%q", string(data))
	}
	if from == nil || from.String() != client.LocalAddr().String() {
		t.Fatalf("来源地址不符合预期：%v", from)
	}

	if err := server.SendTo(from.String(), []byte("pong")); err != nil {
		t.Fatalf("服务端回复失败：%v", err)
	}

	reply, replyFrom, err := client.Receive()
	if err != nil {
		t.Fatalf("客户端接收回复失败：%v", err)
	}
	if string(reply) != "pong" {
		t.Fatalf("回复内容不符合预期：%q", string(reply))
	}
	if replyFrom == nil || replyFrom.String() != server.LocalAddr().String() {
		t.Fatalf("回复来源地址不符合预期：%v", replyFrom)
	}
}

// TestOneShotSend 验证 Send 与 SendString 的一次性发送。
func TestOneShotSend(t *testing.T) {
	server, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	defer server.Close()

	if err := Send(server.LocalAddr().String(), []byte("one-shot")); err != nil {
		t.Fatalf("Send 发送失败：%v", err)
	}
	data, _, err := server.Receive()
	if err != nil {
		t.Fatalf("接收 Send 数据失败：%v", err)
	}
	if string(data) != "one-shot" {
		t.Fatalf("Send 数据不符合预期：%q", string(data))
	}

	if err := SendString(server.LocalAddr().String(), "字符串消息"); err != nil {
		t.Fatalf("SendString 发送失败：%v", err)
	}
	data, _, err = server.Receive()
	if err != nil {
		t.Fatalf("接收 SendString 数据失败：%v", err)
	}
	if string(data) != "字符串消息" {
		t.Fatalf("SendString 数据不符合预期：%q", string(data))
	}
}

// TestReceiveTimeout 验证无数据时接收会因读超时返回错误。
func TestReceiveTimeout(t *testing.T) {
	conn, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	defer conn.Close()

	conn.SetReceiveTimeout(100 * time.Millisecond)

	start := time.Now()
	_, _, err = conn.Receive()
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("期望接收超时错误，实际返回 nil")
	}
	if !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("期望超时错误，实际为：%v", err)
	}
	if elapsed < 100*time.Millisecond {
		t.Fatalf("超时时间过短：%v", elapsed)
	}
}

// TestReceiveAfterClose 验证关闭后接收返回错误。
func TestReceiveAfterClose(t *testing.T) {
	conn, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}

	if err := conn.Close(); err != nil {
		t.Fatalf("关闭连接失败：%v", err)
	}

	if _, _, err := conn.Receive(); err == nil {
		t.Fatal("关闭后接收期望返回错误，实际返回 nil")
	}
}

// TestAddressError 验证地址解析错误返回中文错误信息。
func TestAddressError(t *testing.T) {
	if _, err := Listen("127.0.0.1:bad-port"); err == nil {
		t.Fatal("期望地址错误，实际返回 nil")
	} else if !strings.Contains(err.Error(), "解析本地地址") {
		t.Fatalf("错误信息缺少中文描述：%v", err)
	}

	if err := Send("127.0.0.1:bad-port", []byte("x")); err == nil {
		t.Fatal("期望 Send 地址错误，实际返回 nil")
	} else if !strings.Contains(err.Error(), "解析目标地址") {
		t.Fatalf("错误信息缺少中文描述：%v", err)
	}

	conn, err := Listen("127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败：%v", err)
	}
	defer conn.Close()

	if err := conn.SendTo("127.0.0.1:bad-port", []byte("x")); err == nil {
		t.Fatal("期望 SendTo 地址错误，实际返回 nil")
	} else if !strings.Contains(err.Error(), "解析目标地址") {
		t.Fatalf("错误信息缺少中文描述：%v", err)
	}
}
