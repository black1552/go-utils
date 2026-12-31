# go-utils

[![Go Version](https://img.shields.io/badge/go-1.27-blue)](https://go.dev)

基于 Go 标准库组织的一组通用工具库，覆盖容器、字符串、编码、加解密、系统、网络、配置、调度等常用能力。

- 模块路径：`github.com/black1552/go-utils`
- Go 版本：1.27
- 当前版本：`v1.4.1`

## 特性

- 工具类包全部只依赖标准库，不需要额外引入第三方依赖
- TCP/WebSocket 服务端基于标准库 `net` 与 `gorilla/websocket` 实现，不调用 GoFrame 方法
- 每个导出函数/方法都有中文文档注释与 `示例：` 代码段，可直接 `go doc` 查看
- 提供泛型容器：数组/切片、列表、映射、集合、队列、环形缓冲、二分搜索树、对象池、原子值、动态值
- 提供常用工程能力：类型转换、文件与环境、JSON 路径取值、配置解析、定时任务、会话、模板渲染、HTTP/UDP 客户端等

## 安装

```bash
go get github.com/black1552/go-utils@v1.4.1
```

## 项目结构

| 分类 | 包 |
| --- | --- |
| `container/` | `array`、`list`、`maps`、`set`、`queue`、`ring`、`tree`、`pool`、`atomic`、`variable` |
| `text/` | `str`、`regex` |
| `encoding/` | `base64`、`binary`、`compress`、`hash`、`html`、`ini`、`json`、`properties`、`url`、`xml` |
| `crypto/` | `aes`、`bcrypt`、`des`、`md5`、`rsa`、`sha256`、`sha512` |
| `os/` | `build`、`cache`、`cfg`、`cmd`、`cron`、`ctx`、`env`、`file`、`fsnotify`、`metric`、`mlock`、`mutex`、`proc`、`res`、`rpool`、`session`、`spath`、`time`、`timer`、`view` |
| `net/` | `client`、`http`、`udp` |
| `nosql/` | `redis` |
| `errors/` | `code`、`error` |
| `util/` | `util`、`base64image`、`conv`、`empty`、`jwt`、`meta`、`mode`、`page`、`ptr`、`rand`、`tag`、`uid`、`valid` |
| 根包 | `excel`（Excel 模板生成）、`log`（日志）、`pool`（SQLite 连接池）、`tcp`（TCP 服务端）、`ws`（WebSocket 服务端）、`mqtt/client`（MQTT 客户端） |

> `map`、`type`、`var` 是 Go 关键字，无法直接作为包名，因此分别使用 `maps`、`atomic`、`variable`。### 常用包说明

| 包 | 说明 |
| --- | --- |
| `container/array` | 泛型切片操作：查找、过滤、映射、去重、排序、集合运算、分块、分组等 |
| `container/maps` | 并发安全的泛型映射 |
| `container/set` | 并发安全的泛型集合，支持并集/交集/差集 |
| `container/list` / `queue` / `ring` / `tree` / `pool` | 列表、FIFO 队列、环形缓冲、二叉搜索树、对象池 |
| `container/atomic` / `variable` | 轻量原子值 / 任意值动态封装（类型转换） |
| `text/str` | 字符串判断、拆分、替换、大小写、驼峰/下划线转换等 |
| `text/regex` | 正则匹配、替换、拆分与字面量转义 |
| `encoding/json` | JSON 解析与点路径取值/设置（如 `users.0.name`） |
| `encoding/ini` / `properties` / `xml` | INI、properties 配置解析与 XML 编解码 |
| `encoding/hash` / `base64` / `compress` / `url` | 摘要、Base64、gzip 压缩、URL 编解码 |
| `crypto/aes` / `des` / `rsa` / `md5` / `sha256` / `sha512` / `bcrypt` | 对称/非对称加密、MD5/SHA 摘要与密码哈希 |
| `os/file` | 文件读写、追加、按行读取、复制文件/目录、路径与权限操作 |
| `os/env` / `proc` / `spath` / `build` | 环境变量、进程信息与命令执行、路径查找、构建信息 |
| `os/rpool` | 可复用 goroutine 协程池（对应 GoFrame grpool） |
| `os/cache` / `session` | 带 TTL 的内存缓存 / 滑动过期会话管理 |
| `os/cfg` / `cmd` / `ctx` | 配置加载、命令行参数解析、上下文键值 |
| `os/cron` / `timer` | 任务调度（固定间隔、cron 表达式、`@every`）/ 单任务定时器 |
| `os/view` / `res` / `fsnotify` | 模板渲染、只读资源读取、轮询文件监听 |
| `os/time` | 时间格式化、解析、日期计算与人性化时长 |
| `net/http` / `client` / `udp` | 轻量 HTTP 服务端、HTTP 客户端、UDP 收发 |
| `nosql/redis` | 纯标准库 Redis 客户端（RESP2/3、连接池、全部命令组、发布订阅、集群/哨兵、适配器接口） |
| `excel` | 基于 excelize 的 Excel 模板创建、表头写入、下拉列与居中样式 |
| `util/conv` | 任意类型转换，支持 struct/map/切片互转 |
| `errors/error` / `errors/code` | 增强错误处理（错误码、调用栈、包装/解包、Cause/Equal/Is/As）与常用错误码 |
| `util/base64image` | Base64 图片格式识别、解码与保存（支持 data URI） |
| `util/valid` / `empty` / `page` / `rand` / `uid` / `jwt` / `ptr` | 校验、判空、分页、随机、UUID、JWT、指针工具 |

## 快速开始

### 切片处理

```go
package main

import (
	"fmt"

	"github.com/black1552/go-utils/container/array"
)

func main() {
	nums := []int{1, 2, 3, 4, 5}

	even := array.Filter(nums, func(v int) bool { return v%2 == 0 })
	sum := array.Sum(even)

	fmt.Println(even, sum) // [2 4] 6
}
```

### 类型转换

```go
import (
	"fmt"

	"github.com/black1552/go-utils/util/conv"
)

n := conv.Int("0x1F") // 31
s := conv.String(42)  // "42"

var user struct {
	Name string
	Age  int
}
_ = conv.Struct(map[string]any{"name": "张三", "age": 18}, &user)

fmt.Println(n, s, user.Name, user.Age) // 31 42 张三 18
```

### 容器

```go
import (
	"time"

	"github.com/black1552/go-utils/container/list"
	"github.com/black1552/go-utils/container/maps"
	"github.com/black1552/go-utils/container/set"
	"github.com/black1552/go-utils/os/cache"
)

l := list.New(1, 2, 3)
l.Push(4)

m := maps.New[string, int]()
m.Set("a", 1)

s := set.New("go", "utils")
s.Add("tools")

c := cache.New(5 * time.Minute)
c.Set("token", "abc")
```

### 文件、环境与命令

```go
import (
	"fmt"

	"github.com/black1552/go-utils/os/env"
	"github.com/black1552/go-utils/os/file"
	"github.com/black1552/go-utils/os/proc"
)

mode := env.Get("GIN_MODE", "debug")

_ = file.Mkdir("data/logs")
_ = file.WriteFile("data/logs/app.log", []byte("hello"))

out, err := proc.Shell("go version")
if err == nil {
	fmt.Println(out)
}
fmt.Println(mode)
```

### JSON 路径取值

```go
import (
	"fmt"

	"github.com/black1552/go-utils/encoding/json"
)

j, err := json.NewString(`{"name":"gopher","tags":["go","utils"]}`)
if err != nil {
	panic(err)
}

fmt.Println(j.GetString("name"))   // gopher
fmt.Println(j.GetString("tags.0")) // go
```

### 其他常用工具

```go
import (
	"fmt"

	"github.com/black1552/go-utils/util/page"
	"github.com/black1552/go-utils/util/rand"
	"github.com/black1552/go-utils/util/uid"
)

id := uid.New()          // 例如 "f47ac10b-58cc-4372-a567-0e02b2c3d479"
n := rand.Int(1, 100)    // [1,100] 内的随机数
p := page.New(2, 10, 95) // 第 2 页，每页 10 条，共 95 条

fmt.Println(id, n, p.TotalPage()) // ... 10
```

## 测试

```bash
go test ./...        # 运行全部测试
go vet ./...         # 静态检查
go test -cover ./... # 查看覆盖率
```

## 依赖说明

- `container/`、`text/`、`encoding/`、`crypto/`、`os/`、`net/`、`util/` 下的工具包仅使用 Go 标准库；
- `tcp`、`ws`、`excel`、`log`、`pool`、`mqtt` 等根包复用 `go.mod` 中的依赖：GORM、`paho.mqtt.golang`、`gorilla/websocket`、`lumberjack`、`golang-jwt/jwt`、`excelize` 等；
- 项目代码不再直接调用 GoFrame；SQLite 连接池通过 `gf-common` 间接引入 GoFrame（`go.mod` 中为间接依赖）。

## 版本历史

| 版本 | 说明 |
| --- | --- |
| `v1.4.1` | 新增 README 项目说明 |
| `v1.4.0` | 重构为独立组件包：移除 `utils` 包，按组件拆分并去掉 `g` 前缀（破坏性变更） |
| `v1.3.0` | 新增 38 个独立组件包与全部导出函数的使用示例 |
| `v1.2.1` | 日志级别标签与错误信息全面中文化 |
| `v1.2.0` | 新增数组、类型转换、判空工具 |
| `v1.1.1` | `utils/time` 新增基于当日的加减天数方法 |
| `v1.1.0` | 新增时间漫游与天数差值函数 |
| `v1.0.0` | 首次发布，包含 log、mqtt、pool、tcp、utils、ws 模块 |

## License

仓库暂未声明开源许可证，如需商用或二次分发请先与作者确认。
