package redis

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeCommands 记录命令并返回预设回复的测试服务端。
type fakeCommands struct {
	listener net.Listener
	mu       sync.Mutex
	commands [][]string
}

func startFakeCommands(t *testing.T) (*fakeCommands, string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动测试服务端失败：%v", err)
	}
	server := &fakeCommands{listener: listener}
	go server.accept()
	t.Cleanup(func() { _ = listener.Close() })
	return server, listener.Addr().String()
}

func (s *fakeCommands) accept() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		go s.handle(conn)
	}
}

func (s *fakeCommands) handle(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	var writerMu sync.Mutex

	writeRaw := func(text string) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_, _ = writer.WriteString(text)
		_ = writer.Flush()
	}
	writeSimple := func(text string) { writeRaw("+" + text + "\r\n") }
	writeBulk := func(text string) { writeRaw(fmt.Sprintf("$%d\r\n%s\r\n", len(text), text)) }
	writeInt := func(number int64) { writeRaw(fmt.Sprintf(":%d\r\n", number)) }
	writeArray := func(values ...any) {
		writerMu.Lock()
		defer writerMu.Unlock()
		_ = writeTestArray(writer, values...)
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
		s.mu.Lock()
		s.commands = append(s.commands, args)
		s.mu.Unlock()

		command := strings.ToUpper(args[0])
		switch command {
		case "PING":
			writeSimple("PONG")
		case "SET", "MSET", "HMSET", "LSET", "LTRIM", "RENAME", "FLUSHDB", "FLUSHALL":
			writeSimple("OK")
		case "GET", "HGET", "GETDEL", "GETEX", "GETSET", "LINDEX", "LPOP", "RPOP",
			"SPOP", "SRANDMEMBER", "RANDOMKEY", "RPOPLPUSH", "BRPOPLPUSH":
			writeBulk("v")
		case "MGET", "HMGET", "HKEYS", "HVALS", "HGETALL", "SMEMBERS", "SINTER",
			"SUNION", "SDIFF", "LRANGE", "ZRANGE", "ZREVRANGE", "BLPOP", "BRPOP":
			writeArray("a", "b")
		case "ZSCORE", "ZINCRBY", "INCRBYFLOAT":
			writeBulk("1.5")
		case "TYPE":
			writeSimple("string")
		case "KEYS":
			writeArray("k1", "k2")
		case "SCAN":
			writeRaw("*2\r\n$1\r\n0\r\n*1\r\n$2\r\nk1\r\n")
		case "SCRIPT":
			sub := ""
			if len(args) > 1 {
				sub = strings.ToUpper(args[1])
			}
			switch sub {
			case "LOAD":
				writeBulk("sha")
			case "EXISTS":
				writeArray(int64(1))
			default:
				writeSimple("OK")
			}
		case "EVAL", "EVALSHA":
			writeBulk("ok")
		case "ZADD":
			for _, arg := range args {
				if strings.EqualFold(arg, "INCR") {
					writeBulk("1.5")
					goto next
				}
			}
			writeInt(1)
		default:
			writeInt(1)
		}
	next:
	}
}

func (s *fakeCommands) lastCommand() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.commands) == 0 {
		return nil
	}
	return s.commands[len(s.commands)-1]
}

func assertCommand(t *testing.T, server *fakeCommands, want ...string) {
	t.Helper()
	got := server.lastCommand()
	if len(got) != len(want) {
		t.Fatalf("命令参数 = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("命令参数 = %v, want %v", got, want)
		}
	}
}

func newGroupClient(t *testing.T, address string) *Redis {
	t.Helper()
	client, err := NewWithConfig(&Config{Address: address})
	if err != nil {
		t.Fatalf("NewWithConfig() 返回错误：%v", err)
	}
	t.Cleanup(func() { _ = client.Close(context.Background()) })
	return client
}

func int64Pointer(value int64) *int64 { return &value }

var (
	_ IGroupString    = (*GroupString)(nil)
	_ IGroupHash      = (*GroupHash)(nil)
	_ IGroupList      = (*GroupList)(nil)
	_ IGroupSet       = (*GroupSet)(nil)
	_ IGroupSortedSet = (*GroupSortedSet)(nil)
	_ IGroupGeneric   = (*GroupGeneric)(nil)
	_ IGroupScript    = (*GroupScript)(nil)
	_ IGroupPubSub    = (*GroupPubSub)(nil)
)

func TestStringGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupString()
	ctx := context.Background()

	if _, err := group.Set(ctx, "name", "张三", SetOption{NX: true, TTLOption: TTLOption{EX: int64Pointer(60)}}); err != nil {
		t.Fatalf("Set() 返回错误：%v", err)
	}
	assertCommand(t, server, "SET", "name", "张三", "NX", "EX", "60")

	if _, err := group.Get(ctx, "name"); err != nil {
		t.Fatalf("Get() 返回错误：%v", err)
	}
	assertCommand(t, server, "GET", "name")

	values, err := group.MGet(ctx, "k1", "k2")
	if err != nil {
		t.Fatalf("MGet() 返回错误：%v", err)
	}
	if values["k1"].String() != "a" || values["k2"].String() != "b" {
		t.Fatalf("MGet() = %v", values)
	}
}

func TestHashGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupHash()
	ctx := context.Background()

	if _, err := group.HSet(ctx, "user", map[string]any{"name": "张三"}); err != nil {
		t.Fatalf("HSet() 返回错误：%v", err)
	}
	if got := server.lastCommand(); got[0] != "HSET" || got[1] != "user" {
		t.Fatalf("HSet 命令 = %v", got)
	}

	all, err := group.HGetAll(ctx, "user")
	if err != nil {
		t.Fatalf("HGetAll() 返回错误：%v", err)
	}
	if fields := all.Map(); fields["a"] != "b" {
		t.Fatalf("HGetAll().Map() = %v", fields)
	}

	values, err := group.HMGet(ctx, "user", "name")
	if err != nil {
		t.Fatalf("HMGet() 返回错误：%v", err)
	}
	if len(values) != 2 {
		t.Fatalf("HMGet() 返回 %d 个值, want 2", len(values))
	}
}

func TestListGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupList()
	ctx := context.Background()

	if _, err := group.LPush(ctx, "queue", "a", "b"); err != nil {
		t.Fatalf("LPush() 返回错误：%v", err)
	}
	assertCommand(t, server, "LPUSH", "queue", "a", "b")

	values, err := group.LRange(ctx, "queue", 0, -1)
	if err != nil {
		t.Fatalf("LRange() 返回错误：%v", err)
	}
	if len(values) != 2 {
		t.Fatalf("LRange() 返回 %d 个值, want 2", len(values))
	}
}

func TestSetGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupSet()
	ctx := context.Background()

	if _, err := group.SAdd(ctx, "tags", "go", "redis"); err != nil {
		t.Fatalf("SAdd() 返回错误：%v", err)
	}
	assertCommand(t, server, "SADD", "tags", "go", "redis")

	members, err := group.SMembers(ctx, "tags")
	if err != nil {
		t.Fatalf("SMembers() 返回错误：%v", err)
	}
	if len(members) != 2 {
		t.Fatalf("SMembers() 返回 %d 个成员, want 2", len(members))
	}
}

func TestSortedSetGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupSortedSet()
	ctx := context.Background()

	if _, err := group.ZAdd(ctx, "rank", &ZAddOption{CH: true}, ZAddMember{Score: 1.5, Member: "a"}); err != nil {
		t.Fatalf("ZAdd() 返回错误：%v", err)
	}
	assertCommand(t, server, "ZADD", "rank", "CH", "1.5", "a")

	values, err := group.ZRange(ctx, "rank", 0, -1)
	if err != nil {
		t.Fatalf("ZRange() 返回错误：%v", err)
	}
	if len(values) != 2 {
		t.Fatalf("ZRange() 返回 %d 个值, want 2", len(values))
	}

	score, err := group.ZScore(ctx, "rank", "a")
	if err != nil {
		t.Fatalf("ZScore() 返回错误：%v", err)
	}
	if score != 1.5 {
		t.Fatalf("ZScore() = %v, want 1.5", score)
	}
}

func TestGenericGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupGeneric()
	ctx := context.Background()

	if _, err := group.Expire(ctx, "name", 60, ExpireOption{NX: true}); err != nil {
		t.Fatalf("Expire() 返回错误：%v", err)
	}
	assertCommand(t, server, "EXPIRE", "name", "60", "NX")

	if _, err := group.Keys(ctx, "*"); err != nil {
		t.Fatalf("Keys() 返回错误：%v", err)
	}
	assertCommand(t, server, "KEYS", "*")

	cursor, keys, err := group.Scan(ctx, 0, ScanOption{Match: "k*", Count: 10})
	if err != nil {
		t.Fatalf("Scan() 返回错误：%v", err)
	}
	if cursor != 0 || len(keys) != 1 || keys[0] != "k1" {
		t.Fatalf("Scan() = (%d, %v), want (0, [k1])", cursor, keys)
	}
}

func TestScriptGroup(t *testing.T) {
	server, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupScript()
	ctx := context.Background()

	if sha, err := group.ScriptLoad(ctx, "return 1"); err != nil || sha != "sha" {
		t.Fatalf("ScriptLoad() = (%q, %v)", sha, err)
	}

	result, err := group.ScriptExists(ctx, "sha1", "sha2")
	if err != nil {
		t.Fatalf("ScriptExists() 返回错误：%v", err)
	}
	if !result["sha1"] || result["sha2"] {
		t.Fatalf("ScriptExists() = %v", result)
	}

	if _, err := group.Eval(ctx, "return 1", 1, []string{"k"}, []any{"a"}); err != nil {
		t.Fatalf("Eval() 返回错误：%v", err)
	}
	assertCommand(t, server, "EVAL", "return 1", "1", "k", "a")
}

func TestExpireTimeOption(t *testing.T) {
	_, address := startFakeCommands(t)
	client := newGroupClient(t, address)
	group := client.GroupGeneric()
	ctx := context.Background()

	now := time.Unix(1700000000, 0)
	if _, err := group.ExpireAt(ctx, "name", now); err != nil {
		t.Fatalf("ExpireAt() 返回错误：%v", err)
	}
}
