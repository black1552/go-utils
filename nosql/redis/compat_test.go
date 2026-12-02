package redis

import (
	"bufio"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

type stubAdapter struct{}

func (stubAdapter) GroupGeneric() IGroupGeneric     { return nil }
func (stubAdapter) GroupHash() IGroupHash           { return nil }
func (stubAdapter) GroupList() IGroupList           { return nil }
func (stubAdapter) GroupPubSub() IGroupPubSub       { return nil }
func (stubAdapter) GroupScript() IGroupScript       { return nil }
func (stubAdapter) GroupSet() IGroupSet             { return nil }
func (stubAdapter) GroupSortedSet() IGroupSortedSet { return nil }
func (stubAdapter) GroupString() IGroupString       { return nil }

func (stubAdapter) Do(ctx context.Context, command string, args ...any) (*Result, error) {
	return newResult("adapter:" + command), nil
}
func (stubAdapter) Conn(ctx context.Context) (*Conn, error) {
	return nil, errors.New("no conn")
}
func (stubAdapter) Close(ctx context.Context) error { return nil }
func (stubAdapter) Client() RedisRawClient          { return "raw" }

func TestAdapterDelegation(t *testing.T) {
	client, err := NewWithAdapter(stubAdapter{})
	if err != nil {
		t.Fatalf("NewWithAdapter() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	reply, err := client.Do(context.Background(), "PING")
	if err != nil {
		t.Fatalf("Do() 返回错误：%v", err)
	}
	if got := reply.String(); got != "adapter:PING" {
		t.Fatalf("Do() = %q, want adapter:PING", got)
	}
	if _, ok := client.GetAdapter().(stubAdapter); !ok {
		t.Fatalf("GetAdapter() = %T, want stubAdapter", client.GetAdapter())
	}
	if got := client.Client(); got != "raw" {
		t.Fatalf("Client() = %v, want raw", got)
	}
}

func TestRegisterAdapterFunc(t *testing.T) {
	RegisterAdapterFunc(func(config *Config) Adapter { return stubAdapter{} })
	defer RegisterAdapterFunc(nil)

	client, err := New(&Config{Address: "127.0.0.1:1"})
	if err != nil {
		t.Fatalf("New() 返回错误：%v", err)
	}
	defer client.Close(context.Background())

	reply, err := client.Do(context.Background(), "PING")
	if err != nil {
		t.Fatalf("Do() 返回错误：%v", err)
	}
	if got := reply.String(); got != "adapter:PING" {
		t.Fatalf("Do() = %q, want adapter:PING", got)
	}
}

func TestRESP3Types(t *testing.T) {
	address := startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "HELLO":
			_, _ = writer.WriteString("%1\r\n$6\r\nserver\r\n$5\r\nredis\r\n")
		case "PING":
			_, _ = writer.WriteString("+PONG\r\n")
		case "GET":
			_, _ = writer.WriteString(",1.5\r\n")
		case "HGETALL":
			_, _ = writer.WriteString("%1\r\n$1\r\na\r\n$1\r\nb\r\n")
		case "SMEMBERS":
			_, _ = writer.WriteString("~2\r\n$1\r\na\r\n$1\r\nb\r\n")
		case "BOOL":
			_, _ = writer.WriteString("#t\r\n")
		case "NIL":
			_, _ = writer.WriteString("_\r\n")
		}
	})

	client, err := NewWithConfig(&Config{Address: address, Protocol: 3})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())
	ctx := context.Background()

	if reply, err := client.Do(ctx, "GET", "x"); err != nil || reply.Float64() != 1.5 {
		t.Fatalf("RESP3 double = (%v, %v), want 1.5", reply, err)
	}
	if reply, err := client.Do(ctx, "HGETALL", "h"); err != nil {
		t.Fatalf("RESP3 map 返回错误：%v", err)
	} else if fields := reply.Map(); fields["a"] != "b" {
		t.Fatalf("RESP3 map = %v, want a:b", fields)
	}
	if reply, err := client.Do(ctx, "SMEMBERS", "s"); err != nil {
		t.Fatalf("RESP3 set 返回错误：%v", err)
	} else if got := reply.Strings(); len(got) != 2 {
		t.Fatalf("RESP3 set = %v, want 2 个元素", got)
	}
	if reply, err := client.Do(ctx, "BOOL"); err != nil || !reply.Bool() {
		t.Fatalf("RESP3 bool = (%v, %v), want true", reply, err)
	}
	if reply, err := client.Do(ctx, "NIL"); err != nil || !reply.IsNil() {
		t.Fatalf("RESP3 null = (%v, %v), want nil", reply, err)
	}
}

func TestClusterSlaveOnlyRouting(t *testing.T) {
	replica := startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "READONLY":
			_ = writeRESP(writer, simpleReply("OK"))
		case "GET":
			_ = writeRESP(writer, "replica:"+args[1])
		case "PING":
			_ = writeRESP(writer, simpleReply("PONG"))
		case "CLUSTER":
			_ = writeRESP(writer, []any{})
		}
	})

	var master string
	var masterMu sync.Mutex
	masterGets := 0
	master = startRespServer(t, func(args []string, writer *bufio.Writer) {
		switch strings.ToUpper(args[0]) {
		case "CLUSTER":
			host, masterPort := hostPort(t, master)
			_, replicaPort := hostPort(t, replica)
			_ = writeRESP(writer, []any{
				[]any{0, 16383, []any{host, masterPort}, []any{host, replicaPort}},
			})
		case "GET":
			masterMu.Lock()
			masterGets++
			masterMu.Unlock()
			_ = writeRESP(writer, "master:"+args[1])
		case "SET":
			_ = writeRESP(writer, simpleReply("OK"))
		case "PING":
			_ = writeRESP(writer, simpleReply("PONG"))
		}
	})

	client, err := NewWithConfig(&Config{Cluster: true, SlaveOnly: true, Address: master})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	defer client.Close(context.Background())
	ctx := context.Background()

	reply, err := client.Do(ctx, "GET", "hello")
	if err != nil {
		t.Fatalf("GET 返回错误：%v", err)
	}
	if got := reply.String(); got != "replica:hello" {
		t.Fatalf("SlaveOnly GET = %q, want replica:hello", got)
	}
	masterMu.Lock()
	gets := masterGets
	masterMu.Unlock()
	if gets != 0 {
		t.Fatalf("SlaveOnly GET 不应访问主节点，实际访问 %d 次", gets)
	}

	if _, err := client.Do(ctx, "SET", "hello", "v"); err != nil {
		t.Fatalf("SET 返回错误：%v", err)
	}
}

func TestClusterReadCommand(t *testing.T) {
	cases := map[string]bool{
		"GET":    true,
		"MGET":   true,
		"SET":    false,
		"DEL":    false,
		"HSET":   false,
		"HGET":   true,
		"ZADD":   false,
		"ZRANGE": true,
	}
	for command, want := range cases {
		if got := isReadCommand(command); got != want {
			t.Errorf("isReadCommand(%q) = %v, want %v", command, got, want)
		}
	}
}

func TestAdapterNil(t *testing.T) {
	if _, err := NewWithAdapter(nil); err == nil {
		t.Fatal("NewWithAdapter(nil) 应返回错误")
	}
}
