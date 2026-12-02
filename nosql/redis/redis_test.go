package redis

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeRedis 是一个仅用于测试的最小 RESP2 服务端。
type fakeRedis struct {
	listener net.Listener
	mu       sync.Mutex
	store    map[string]string
	commands []string
}

func startFakeRedis(t *testing.T) (*fakeRedis, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动测试 Redis 服务端失败：%v", err)
	}
	server := &fakeRedis{
		listener: listener,
		store:    make(map[string]string),
	}
	go server.accept()
	t.Cleanup(func() {
		_ = listener.Close()
	})
	return server, listener.Addr().String()
}

func (s *fakeRedis) accept() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *fakeRedis) handle(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	var writerMu sync.Mutex

	simple := func(text string) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_, _ = fmt.Fprintf(writer, "+%s\r\n", text)
		_ = writer.Flush()
	}
	bulk := func(text string) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_, _ = fmt.Fprintf(writer, "$%d\r\n%s\r\n", len(text), text)
		_ = writer.Flush()
	}
	integer := func(number int64) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_, _ = fmt.Fprintf(writer, ":%d\r\n", number)
		_ = writer.Flush()
	}
	array := func(values ...any) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_ = writeTestArray(writer, values...)
		_ = writer.Flush()
	}
	errorReply := func(message string) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_, _ = fmt.Fprintf(writer, "-%s\r\n", message)
		_ = writer.Flush()
	}

	for {
		args, err := readRequest(reader)
		if err != nil {
			return
		}
		if len(args) == 0 {
			continue
		}
		command := strings.ToUpper(args[0])
		s.mu.Lock()
		s.commands = append(s.commands, command)
		s.mu.Unlock()

		switch command {
		case "PING":
			simple("PONG")
		case "AUTH", "SELECT":
			simple("OK")
		case "SET":
			if len(args) < 3 {
				errorReply("ERR wrong number of arguments")
				continue
			}
			s.mu.Lock()
			s.store[args[1]] = args[2]
			s.mu.Unlock()
			simple("OK")
		case "GET":
			s.mu.Lock()
			value, ok := s.store[args[1]]
			s.mu.Unlock()
			if !ok {
				writerMu.Lock()
				_ = writeTestNull(writer)
				_ = writer.Flush()
				writerMu.Unlock()
				continue
			}
			bulk(value)
		case "DEL":
			count := int64(0)
			s.mu.Lock()
			for _, key := range args[1:] {
				if _, ok := s.store[key]; ok {
					delete(s.store, key)
					count++
				}
			}
			s.mu.Unlock()
			integer(count)
		case "INCR":
			s.mu.Lock()
			current, _ := strconv.ParseInt(s.store[args[1]], 10, 64)
			current++
			s.store[args[1]] = strconv.FormatInt(current, 10)
			s.mu.Unlock()
			integer(current)
		case "SUBSCRIBE":
			for index, channel := range args[1:] {
				array("subscribe", channel, int64(index+1))
			}
			if len(args) > 1 {
				array("message", args[1], "hello")
			}
		case "PSUBSCRIBE":
			for index, pattern := range args[1:] {
				array("psubscribe", pattern, int64(index+1))
			}
			if len(args) > 1 {
				array("pmessage", args[1], "news.1", "hello")
			}
		case "QUIT":
			simple("OK")
			return
		default:
			errorReply("ERR unknown command '" + args[0] + "'")
		}
	}
}

// readRequest 读取一条 RESP 数组命令。
func readRequest(reader *bufio.Reader) ([]string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return nil, nil
	}
	if !strings.HasPrefix(line, "*") {
		return strings.Fields(line), nil
	}
	count, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, count)
	for i := 0; i < count; i++ {
		header, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		header = strings.TrimSpace(header)
		if !strings.HasPrefix(header, "$") {
			return nil, fmt.Errorf("无效的请求：%q", header)
		}
		length, err := strconv.Atoi(header[1:])
		if err != nil {
			return nil, err
		}
		data := make([]byte, length)
		if _, err := io.ReadFull(reader, data); err != nil {
			return nil, err
		}
		if _, err := reader.Discard(2); err != nil {
			return nil, err
		}
		args = append(args, string(data))
	}
	return args, nil
}

// writeTestArray 写入数组回复。
func writeTestArray(writer *bufio.Writer, values ...any) error {
	if _, err := fmt.Fprintf(writer, "*%d\r\n", len(values)); err != nil {
		return err
	}
	for _, value := range values {
		switch v := value.(type) {
		case int64:
			if _, err := fmt.Fprintf(writer, ":%d\r\n", v); err != nil {
				return err
			}
		default:
			text := fmt.Sprint(value)
			if _, err := fmt.Fprintf(writer, "$%d\r\n%s\r\n", len(text), text); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeTestError 写入错误回复。
func writeTestError(writer *bufio.Writer, message string) {
	_, _ = fmt.Fprintf(writer, "-%s\r\n", message)
	_ = writer.Flush()
}

// writeTestNull 写入空批量字符串。
func writeTestNull(writer *bufio.Writer) error {
	_, err := writer.WriteString("$-1\r\n")
	return err
}

func TestDoAndBasicCommands(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	reply, err := client.Do(context.Background(), "PING")
	if err != nil {
		t.Fatalf("PING 返回错误：%v", err)
	}
	if got := reply.String(); got != "PONG" {
		t.Fatalf("PING = %q, want PONG", got)
	}

	if _, err := client.Do(context.Background(), "SET", "name", "张三"); err != nil {
		t.Fatalf("SET 返回错误：%v", err)
	}
	reply, err = client.Do(context.Background(), "GET", "name")
	if err != nil {
		t.Fatalf("GET 返回错误：%v", err)
	}
	if got := reply.String(); got != "张三" {
		t.Fatalf("GET = %q, want 张三", got)
	}

	reply, err = client.Do(context.Background(), "INCR", "counter")
	if err != nil {
		t.Fatalf("INCR 返回错误：%v", err)
	}
	if got := reply.Int64(); got != 1 {
		t.Fatalf("INCR = %d, want 1", got)
	}

	reply, err = client.Do(context.Background(), "DEL", "name", "counter")
	if err != nil {
		t.Fatalf("DEL 返回错误：%v", err)
	}
	if got := reply.Int64(); got != 2 {
		t.Fatalf("DEL = %d, want 2", got)
	}
}

func TestNilReply(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	reply, err := client.Do(context.Background(), "GET", "missing")
	if err != nil {
		t.Fatalf("GET 返回错误：%v", err)
	}
	if !reply.IsNil() {
		t.Fatalf("GET missing = %#v, want nil", reply.Interface())
	}
	if got := reply.String(); got != "" {
		t.Fatalf("nil 结果 String() = %q, want 空字符串", got)
	}
}

func TestErrorReply(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	if _, err := client.Do(context.Background(), "UNKNOWN"); err == nil {
		t.Fatal("未知命令应返回错误")
	}
}

func TestConnectionPoolConcurrency(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address, MaxActive: 5, MaxIdle: 5})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	var waitGroup sync.WaitGroup
	errs := make(chan error, 50)
	for i := 0; i < 50; i++ {
		waitGroup.Add(1)
		go func() {
			defer waitGroup.Done()
			reply, err := client.Do(context.Background(), "PING")
			if err != nil {
				errs <- err
				return
			}
			if reply.String() != "PONG" {
				errs <- fmt.Errorf("PING = %q", reply.String())
			}
		}()
	}
	waitGroup.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("并发请求失败：%v", err)
	}
}

func TestAuthAndSelect(t *testing.T) {
	server, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address, User: "user", Pass: "pass", Db: 2})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	if _, err := client.Do(context.Background(), "PING"); err != nil {
		t.Fatalf("PING 返回错误：%v", err)
	}

	server.mu.Lock()
	defer server.mu.Unlock()
	var hasAuth, hasSelect bool
	for _, command := range server.commands {
		switch command {
		case "AUTH":
			hasAuth = true
		case "SELECT":
			hasSelect = true
		}
	}
	if !hasAuth {
		t.Fatal("连接初始化应发送 AUTH")
	}
	if !hasSelect {
		t.Fatal("连接初始化应发送 SELECT")
	}
}

func TestSubscribeAndReceiveMessage(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, subscriptions, err := client.Subscribe(ctx, "news")
	if err != nil {
		t.Fatalf("Subscribe() 返回错误：%v", err)
	}
	defer conn.Close(ctx)

	if len(subscriptions) != 1 {
		t.Fatalf("订阅数量 = %d, want 1", len(subscriptions))
	}
	if subscriptions[0].Kind != "subscribe" || subscriptions[0].Channel != "news" {
		t.Fatalf("订阅信息 = %+v, want subscribe news", subscriptions[0])
	}

	message, err := conn.ReceiveMessage(ctx)
	if err != nil {
		t.Fatalf("ReceiveMessage() 返回错误：%v", err)
	}
	if message.Channel != "news" || message.Payload != "hello" {
		t.Fatalf("消息 = %+v, want channel=news payload=hello", message)
	}
}

func TestCloseClient(t *testing.T) {
	_, address := startFakeRedis(t)
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	if err := client.Close(context.Background()); err != nil {
		t.Fatalf("Close() 返回错误：%v", err)
	}
	if _, err := client.Do(context.Background(), "PING"); err == nil {
		t.Fatal("关闭后 Do() 应返回错误")
	}
}

func TestConfigFromMap(t *testing.T) {
	config, err := ConfigFromMap(map[string]any{
		"address":     "127.0.0.1:6379",
		"db":          1,
		"dialTimeout": 5,
	})
	if err != nil {
		t.Fatalf("ConfigFromMap() 返回错误：%v", err)
	}
	if config.Address != "127.0.0.1:6379" || config.Db != 1 {
		t.Fatalf("解析配置 = %+v", config)
	}
	if config.DialTimeout != 5*time.Second {
		t.Fatalf("DialTimeout = %v, want 5s", config.DialTimeout)
	}
}
