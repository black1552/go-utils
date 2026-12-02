// Package rpool 基于标准库实现可复用的 goroutine 协程池，对应 GoFrame 的 os/grpool。
//
// 协程池按需创建 worker，可限制最大并发数，支持暂停/恢复、动态调整容量、
// 清理排队任务以及 panic 恢复。所有实现仅依赖 Go 标准库。
//
// 公开 API 与 GoFrame grpool 保持一致：
//   - 创建：New、NewWithOption
//   - 任务：Add、AddWithRecover
//   - 状态：Size、Jobs、Cap、IsClosed、IsPaused
//   - 控制：SetCap、Pause、Resume、ClearJobs、Close
//
// 示例：
//
//	pool := rpool.New(10)
//	defer pool.Close()
//	err := pool.Add(context.Background(), func(ctx context.Context) {
//		fmt.Println("hello")
//	})
package rpool

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Func 是协程池执行的任务函数，参数为任务上下文。
type Func func(ctx context.Context)

// LimitChangerFunc 用于动态调整协程池的最大并发数。
//
// 函数应更新 value 并在确实发生变化时返回 true；返回 false 表示未变化。
// 该函数由协程池的 supervisor 定时调用。
type LimitChangerFunc func(ctx context.Context, value *atomic.Int64) (changed bool)

// RecoverFunc 是任务发生 panic 时的恢复函数，参数为任务上下文与 panic 值。
type RecoverFunc func(ctx context.Context, exception error)

// Pool 是协程池对象。
type Pool struct {
	limit        atomic.Int64 // 最大协程数，-1 表示不限制
	count        atomic.Int64 // 当前运行的协程数
	queue        *jobQueue    // 等待执行的任务队列
	closed       atomic.Bool  // 是否已关闭
	paused       atomic.Bool  // 是否已暂停
	limitChanger LimitChangerFunc
	limitChanged atomic.Bool // 容量是否变化，供 supervisor 调整 worker

	supervisorMu      sync.Mutex
	supervisorStop    chan struct{}
	supervisorRunning bool
}

// PoolOption 是创建协程池的选项。
type PoolOption struct {
	Limit        int              // 最大协程数，小于等于 0 表示不限制
	LimitChanger LimitChangerFunc // 动态调整最大协程数的函数，可为 nil
}

// poolItem 是队列中的任务项。
type poolItem struct {
	ctx context.Context
	fn  Func
}

const (
	minSupervisorTimerDuration = 500 * time.Millisecond
	maxSupervisorTimerDuration = 1500 * time.Millisecond
)

// defaultPool 是包级默认协程池。
var defaultPool = New()

// New 创建一个新的协程池。
//
// limit 为最大协程数；不传或传入小于等于 0 的值表示不限制并发数。
//
// 示例：
//
//	pool := rpool.New(10) // 最多 10 个协程
//	unlimited := rpool.New() // 不限制
func New(limit ...int) *Pool {
	if len(limit) == 0 {
		return NewWithOption(PoolOption{Limit: -1})
	}
	return NewWithOption(PoolOption{Limit: limit[0]})
}

// NewWithOption 使用选项创建协程池。
//
// 示例：
//
//	pool := rpool.NewWithOption(rpool.PoolOption{
//		Limit: 10,
//		LimitChanger: func(ctx context.Context, value *atomic.Int64) bool {
//			value.Store(20)
//			return true
//		},
//	})
func NewWithOption(option ...PoolOption) *Pool {
	var opt PoolOption
	if len(option) > 0 {
		opt = option[0]
	}

	pool := &Pool{
		queue:        newJobQueue(),
		limitChanger: opt.LimitChanger,
	}
	if opt.Limit > 0 {
		pool.limit.Store(int64(opt.Limit))
	} else {
		pool.limit.Store(-1)
	}
	pool.startSupervisor()
	return pool
}

// Add 向默认协程池添加一个异步任务。
//
// 示例：
//
//	err := rpool.Add(context.Background(), func(ctx context.Context) {
//		fmt.Println("hello")
//	})
func Add(ctx context.Context, f Func) error {
	return defaultPool.Add(ctx, f)
}

// AddWithRecover 向默认协程池添加任务，并在任务 panic 时调用 recoverFunc。
//
// recoverFunc 为 nil 时忽略 panic。
//
// 示例：
//
//	err := rpool.AddWithRecover(context.Background(),
//		func(ctx context.Context) { panic("boom") },
//		func(ctx context.Context, err error) { fmt.Println(err) },
//	)
func AddWithRecover(ctx context.Context, userFunc Func, recoverFunc RecoverFunc) error {
	return defaultPool.AddWithRecover(ctx, userFunc, recoverFunc)
}

// Size 返回默认协程池当前运行的协程数。
func Size() int {
	return defaultPool.Size()
}

// Jobs 返回默认协程池当前排队等待执行的任务数。
func Jobs() int {
	return defaultPool.Jobs()
}

// Pause 暂停默认协程池。
func Pause() bool {
	return defaultPool.Pause()
}

// IsPaused 返回默认协程池是否已暂停。
func IsPaused() bool {
	return defaultPool.IsPaused()
}

// Resume 恢复默认协程池。
func Resume() bool {
	return defaultPool.Resume()
}
