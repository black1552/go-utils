// Package timer 基于标准库 time 提供轻量级的单任务定时器。
//
// Entry 由 Add 或 AddOnce 创建，创建后立即开始计时。每个 Entry 独立
// 运行在自己的 goroutine 中，任务回调中的 panic 会被 recover，不会影响
// 其它 Entry。Stop、Reset、IsRunning 均可并发调用。
//
// 与 GoFrame timer 的差异：
// GoFrame 的 timer 使用统一的时间轮管理所有任务，任务按固定 tick 对齐，
// 并支持任务状态、单例、执行次数、上下文等特性；本实现每个 Entry 使用
// 一个独立的 time.Timer，按“回调执行结束后再等待间隔”的方式计时，因此
// 回调耗时会使实际触发间隔略大于设定值，且不提供状态、单例等能力。
// 需要统一节拍或日历规则调度时，请使用 GoFrame 的 timer。
//
// 示例：
//
//	entry := timer.Add(2*time.Second, func() {
//		fmt.Println("tick")
//	})
//	defer entry.Stop()
package timer

import (
	"sync"
	"time"
)

// Entry 表示一个定时任务，由 Add 或 AddOnce 创建。
//
// Entry 的零值不可直接使用，请通过 Add 或 AddOnce 获取实例。
// Entry 的方法允许并发调用；对 nil 指针调用 Stop、Reset、IsRunning
// 不会 panic，其中 Stop 与 Reset 视为空操作，IsRunning 返回 false。
type Entry struct {
	mu       sync.Mutex    // 保护以下字段
	interval time.Duration // 当前触发间隔或延迟
	job      func()        // 任务回调
	once     bool          // 是否为一次性任务
	stop     chan struct{} // 当前这一代的停止通道
	reset    chan struct{} // 当前这一代的间隔变更通知，容量为 1
	running  bool          // 是否正在运行
	gen      uint64        // 运行代数，避免旧 goroutine 修改新一代状态
}

// Add 创建一个每隔 interval 触发一次的周期任务并立即启动。
//
// interval 必须大于 0 且 job 不能为 nil，否则返回 nil。
// 每次回调执行结束后会按当前间隔重新计时。
//
// 示例：
//
//	entry := timer.Add(2*time.Second, func() {
//		fmt.Println("执行一次")
//	})
//	defer entry.Stop()
func Add(interval time.Duration, job func()) *Entry {
	if interval <= 0 || job == nil {
		return nil
	}
	return newEntry(interval, job, false)
}

// AddOnce 创建一个延迟 delay 后只触发一次的任务并立即启动。
//
// delay 必须大于 0 且 job 不能为 nil，否则返回 nil。
// 任务触发后会自动停止，IsRunning 返回 false；此时调用 Reset 可以
// 重新开始一次倒计时。
//
// 示例：
//
//	entry := timer.AddOnce(3*time.Second, func() {
//		fmt.Println("3 秒后执行一次")
//	})
func AddOnce(delay time.Duration, job func()) *Entry {
	if delay <= 0 || job == nil {
		return nil
	}
	return newEntry(delay, job, true)
}

// newEntry 创建并启动一个 Entry。
func newEntry(interval time.Duration, job func(), once bool) *Entry {
	e := &Entry{interval: interval, job: job, once: once}
	e.mu.Lock()
	e.startLocked()
	e.mu.Unlock()
	return e
}

// Start 启动任务；任务已在运行时不执行任何操作。
//
// Entry 在创建时已经自动启动，Start 仅用于把已停止的任务重新启动。
//
// 示例：
//
//	entry.Stop()
//	entry.Start()
func (e *Entry) Start() {
	if e == nil {
		return
	}
	e.mu.Lock()
	if !e.running {
		e.startLocked()
	}
	e.mu.Unlock()
}

// Stop 停止任务，停止后不会再触发新的回调。
//
// Stop 不会等待正在执行的回调，回调会继续执行完成；重复调用或对 nil
// 调用是安全的。停止后可以调用 Reset 重新启动任务。
//
// 示例：
//
//	entry.Stop()
func (e *Entry) Stop() {
	if e == nil {
		return
	}
	e.mu.Lock()
	if !e.running {
		e.mu.Unlock()
		return
	}
	e.running = false
	stop := e.stop
	e.mu.Unlock()
	close(stop)
}

// Reset 使用新的间隔（或延迟）重置任务，并重新开始计时。
//
// 任务正在运行时，新的间隔会在当前回调结束后生效；任务已停止或一次性
// 任务已触发完成时，Reset 会使用新间隔重新启动任务。interval 小于等于
// 0 时等价于 Stop。对 nil 调用是安全的。
//
// 示例：
//
//	entry.Reset(500 * time.Millisecond)
func (e *Entry) Reset(interval time.Duration) {
	if e == nil {
		return
	}
	if interval <= 0 {
		e.Stop()
		return
	}

	e.mu.Lock()
	e.interval = interval
	if !e.running {
		e.startLocked()
		e.mu.Unlock()
		return
	}
	reset := e.reset
	e.mu.Unlock()

	// 非阻塞通知：即使 Reset 在回调内部调用也不会阻塞。
	select {
	case reset <- struct{}{}:
	default:
		// 已有待处理的间隔变更，执行循环会读取最新的 interval。
	}
}

// IsRunning 返回任务当前是否正在运行。
//
// 一次性任务触发后返回 false，停止的任务返回 false；对 nil 调用返回 false。
//
// 示例：
//
//	if entry.IsRunning() {
//		fmt.Println("任务正在运行")
//	}
func (e *Entry) IsRunning() bool {
	if e == nil {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

// startLocked 启动新一代执行循环，调用方必须持有 e.mu。
func (e *Entry) startLocked() {
	e.gen++
	gen := e.gen
	stop := make(chan struct{})
	reset := make(chan struct{}, 1)
	e.stop = stop
	e.reset = reset
	e.running = true
	go e.run(gen, stop, reset)
}

// run 是任务的执行循环。
func (e *Entry) run(gen uint64, stop <-chan struct{}, reset <-chan struct{}) {
	e.mu.Lock()
	interval := e.interval
	once := e.once
	job := e.job
	e.mu.Unlock()

	timer := time.NewTimer(interval)
	defer timer.Stop()

	for {
		select {
		case <-stop:
			return
		case <-reset:
			e.mu.Lock()
			interval = e.interval
			e.mu.Unlock()
			resetTimer(timer, interval)
		case <-timer.C:
			// Stop 可能刚好关闭了停止通道，优先结束本次执行。
			select {
			case <-stop:
				return
			default:
			}
			callJob(job)
			if once {
				e.finish(gen)
				return
			}
			e.mu.Lock()
			interval = e.interval
			e.mu.Unlock()
			timer.Reset(interval)
		}
	}
}

// finish 在一次性任务完成后把当前这一代标记为停止。
func (e *Entry) finish(gen uint64) {
	e.mu.Lock()
	if e.gen == gen {
		e.running = false
	}
	e.mu.Unlock()
}

// callJob 执行回调，并捕获 panic，避免影响定时器。
func callJob(job func()) {
	defer func() {
		_ = recover()
	}()
	job()
}

// resetTimer 停止并重置定时器，只能由执行循环所在的 goroutine 调用。
func resetTimer(timer *time.Timer, interval time.Duration) {
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	timer.Reset(interval)
}
