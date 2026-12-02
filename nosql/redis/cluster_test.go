package redis

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"testing"
)

type simpleReply string
type errorReply string

func writeRESP(writer *bufio.Writer, value any) error {
	switch v := value.(type) {
	case nil:
		_, err := writer.WriteString("$-1\r\n")
		return err
	case simpleReply:
		_, err := fmt.Fprintf(writer, "+%s\r\n", string(v))
		return err
	case errorReply:
		_, err := fmt.Fprintf(writer, "-%s\r\n", string(v))
		return err
	case string:
		_, err := fmt.Fprintf(writer, "$%d\r\n%s\r\n", len(v), v)
		return err
	case int:
		_, err := fmt.Fprintf(writer, ":%d\r\n", v)
		return err
	case int64:
		_, err := fmt.Fprintf(writer, ":%d\r\n", v)
		return err
	case []any:
		if _, err := fmt.Fprintf(writer, "*%d\r\n", len(v)); err != nil {
			return err
		}
		for _, item := range v {
			if err := writeRESP(writer, item); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("不支持的测试回复类型：%T", value)
	}
}

func startRespServer(t *testing.T, handler func(args []string, writer *bufio.Writer)) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动测试服务端失败：%v", err)
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				reader := bufio.NewReader(conn)
				writer := bufio.NewWriter(conn)
				for {
					args, err := readRequest(reader)
					if err != nil {
						return
					}
					if len(args) == 0 {
						continue
					}
					handler(args, writer)
					_ = writer.Flush()
				}
			}(conn)
		}
	}()
	t.Cleanup(func() { _ = listener.Close() })
	return listener.Addr().String()
}

func hostPort(t *testing.T, address string) (string, int) {
	t.Helper()
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		t.Fatalf("解析地址失败：%v", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatalf("解析端口失败：%v", err)
	}
	return host, port
}

func TestKeySlot(t *testing.T) {
	cases := map[string]int{
		"foo":   12182,
		"bar":   5061,
		"hello": 866,
	}
	for key, want := range cases {
		if got := keySlot(key); got != want {
			t.Errorf("keySlot(%q) = %d, want %d", key, got, want)
		}
	}
	if keySlot("{user}:1") != keySlot("{user}:2") {
		t.Fatal("相同 hash tag 的 key 应落在同一个槽位")
	}
}

func TestClusterRoutingAndMovedRedirect(t *testing.T) {
	// B 节点处理 8192-16383 槽位。
	nodeB := startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "GET":
			_ = writeRESP(writer, "value:"+args[1])
		case "ASKING":
			_ = writeRESP(writer, simpleReply("OK"))
		case "PING":
			_ = writeRESP(writer, simpleReply("PONG"))
		case "CLUSTER":
			_ = writeRESP(writer, []any{})
		}
	})
	_, _ = hostPort(t, nodeB)

	// A 节点对外声称拥有全部槽位，从而让客户端先把请求发到 A，再触发 MOVED。
	var nodeA string
	nodeA = startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "CLUSTER":
			if len(args) > 1 && strings.EqualFold(args[1], "SLOTS") {
				host, portA := hostPort(t, nodeA)
				_ = writeRESP(writer, []any{
					[]any{0, 16383, []any{host, portA}},
				})
				return
			}
			_ = writeRESP(writer, []any{})
		case "GET":
			if args[1] == "foo" {
				_ = writeRESP(writer, errorReply("MOVED 12182 "+nodeB))
				return
			}
			_ = writeRESP(writer, "value:"+args[1])
		case "PING":
			_ = writeRESP(writer, simpleReply("PONG"))
		}
	})

	client, err := NewWithConfig(&Config{Cluster: true, Address: nodeA})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	// foo 的槽位在 B 节点范围内，A 返回 MOVED 后应自动重定向到 B。
	reply, err := client.Do(context.Background(), "GET", "foo")
	if err != nil {
		t.Fatalf("GET foo 返回错误：%v", err)
	}
	if got := reply.String(); got != "value:foo" {
		t.Fatalf("GET foo = %q, want value:foo", got)
	}

	// hello 的槽位在 A 节点范围内，应直接由 A 处理。
	reply, err = client.Do(context.Background(), "GET", "hello")
	if err != nil {
		t.Fatalf("GET hello 返回错误：%v", err)
	}
	if got := reply.String(); got != "value:hello" {
		t.Fatalf("GET hello = %q, want value:hello", got)
	}
}

func TestSentinelMasterDiscovery(t *testing.T) {
	master := startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "AUTH":
			_ = writeRESP(writer, simpleReply("OK"))
		case "SELECT":
			_ = writeRESP(writer, simpleReply("OK"))
		case "GET":
			_ = writeRESP(writer, "value:"+args[1])
		case "PING":
			_ = writeRESP(writer, simpleReply("PONG"))
		}
	})

	sentinel := startRespServer(t, func(args []string, writer *bufio.Writer) {
		if strings.EqualFold(args[0], "SENTINEL") {
			host, port := hostPort(t, master)
			_ = writeRESP(writer, []any{host, port})
			return
		}
		_ = writeRESP(writer, simpleReply("OK"))
	})

	client, err := NewWithConfig(&Config{
		Address:    sentinel,
		MasterName: "mymaster",
		Pass:       "pass",
	})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	reply, err := client.Do(context.Background(), "GET", "name")
	if err != nil {
		t.Fatalf("GET 返回错误：%v", err)
	}
	if got := reply.String(); got != "value:name" {
		t.Fatalf("GET = %q, want value:name", got)
	}
}

func TestClusterConnUnsupported(t *testing.T) {
	var node string
	node = startRespServer(t, func(args []string, writer *bufio.Writer) {
		if strings.EqualFold(args[0], "CLUSTER") {
			host, port := hostPort(t, node)
			_ = writeRESP(writer, []any{[]any{0, 16383, []any{host, port}}})
			return
		}
		_ = writeRESP(writer, simpleReply("PONG"))
	})
	client, err := NewWithConfig(&Config{Cluster: true, Address: node})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	if _, err := client.Conn(context.Background()); err == nil {
		t.Fatal("集群模式 Conn() 应返回错误")
	}
}
