// Package cron 基于标准库 time 与 sync 提供轻量级任务调度能力。
//
// 调度器支持三类任务：
//   - 周期任务：每隔固定间隔触发一次，由 Add 注册；
//   - 一次性任务：延迟指定时间后触发一次，由 AddOnce 注册；
//   - 日历任务：按 cron 表达式或 @every 触发，由 AddCron 注册。
//
// cron 表达式支持 6 字段（秒 分 时 日 月 周）与 5 字段（分 时 日 月 周），
// 字段支持 *、?、列表（1,2,3）、范围（1-5）、步长（*/5、1-10/2）以及
// JAN-DEC、SUN-SAT 缩写；日与周同时受限时按“或”匹配。除 @every 5s 这类
// 固定间隔外，还支持 @yearly、@annually、@monthly、@weekly、@daily、
// @midnight、@hourly 描述符。
//
// 每个任务运行在独立的 goroutine 中，任务回调中的 panic 会被 recover，
// 不会影响调度器或其它任务。Scheduler 的所有方法均可并发调用。
//
// 示例：
//
//	scheduler := cron.New()
//	scheduler.Add(5*time.Second, func() {
//		fmt.Println("hello")
//	})
//	_, _ = scheduler.AddCron("0 */5 * * * *", func() {
//		fmt.Println("每 5 分钟执行一次")
//	})
//	if err := scheduler.Start(); err != nil {
//		log.Fatal(err)
//	}
//	defer scheduler.Stop()

package cron

import (
	"errors"
	"sync"
	"time"
)

// ErrAlreadyRunning 表示调度器已经处于启动状态，不能重复启动。
var ErrAlreadyRunning = errors.New("cron: 调度器已经启动")

// task 表示一个已注册的调度任务。
//
// stop 与 stopped 描述当前这一代运行所使用的停止通道；每次 Start 都会
// 重新创建停止通道，因此任务可以在 Stop 之后再次启动。
type task struct {
	id       int
	interval time.Duration
	once     bool
	spec     *cronSpec
	job      func()
	stop     chan struct{}
	stopped  bool
}

// Scheduler 是一个并发安全的间隔式任务调度器。
//
// 创建后需要调用 Start 启动；运行期间可以继续添加或移除任务。
// Stop 会停止所有任务，但保留已注册的周期任务，再次调用 Start 时
// 它们会恢复运行。
type Scheduler struct {
	mu        sync.Mutex
	lifecycle sync.Mutex // 串行化 Start 与 Stop，避免重启与等待交错
	tasks     map[int]*task
	nextID    int
	running   bool
	wg        sync.WaitGroup
}

// New 创建一个尚未启动的调度器。
//
// 示例：
//
//	scheduler := cron.New()
func New() *Scheduler {
	return &Scheduler{tasks: make(map[int]*task)}
}

// Add 注册一个每隔 interval 触发一次的周期任务，并返回任务 ID。
//
// interval 必须大于 0 且 job 不能为 nil，否则不注册并返回 0。
// 调度器未启动时只注册任务，任务在 Start 后开始运行；调度器已启动时
// 任务立即开始运行。任务 ID 在同一个调度器内唯一且不会被复用。
//
// 示例：
//
//	id := scheduler.Add(10*time.Second, func() {
//		fmt.Println("每 10 秒执行一次")
//	})
func (s *Scheduler) Add(interval time.Duration, job func()) int {
	if interval <= 0 || job == nil {
		return 0
	}
	return s.add(interval, false, job)
}

// AddOnce 注册一个延迟 delay 后只触发一次的任务，并返回任务 ID。
//
// delay 必须大于 0 且 job 不能为 nil，否则不注册并返回 0。
// 调度器未启动时，倒计时从 Start 开始；调度器已启动时立即开始倒计时。
// 任务触发后会自动从调度器中移除。若任务尚未触发时调用 Stop，
// 再次 Start 会重新开始倒计时。
//
// 示例：
//
//	id := scheduler.AddOnce(3*time.Second, func() {
//		fmt.Println("3 秒后执行一次")
//	})
func (s *Scheduler) AddOnce(delay time.Duration, job func()) int {
	if delay <= 0 || job == nil {
		return 0
	}
	return s.add(delay, true, job)
}

// AddCron 注册一个按 cron 表达式或 @every 调度的任务，并返回任务 ID。
//
// 支持 6 字段（秒 分 时 日 月 周）与 5 字段（分 时 日 月 周）表达式，
// 支持 *、?、列表、范围、步长以及 JAN-DEC、SUN-SAT 缩写，也支持
// @every 5s、@daily、@hourly 等描述符。表达式非法或 job 为 nil 时
// 返回错误且不注册任务。调度器未启动时只注册任务，Start 后开始运行；
// 调度器已启动时任务立即开始运行。
//
// 示例：
//
//	id, err := scheduler.AddCron("0 */5 * * * *", func() {
//		fmt.Println("每 5 分钟执行一次")
//	})
//	if err != nil {
//		log.Println(err)
//	}
func (s *Scheduler) AddCron(expression string, job func()) (int, error) {
	spec, err := parseCron(expression)
	if err != nil {
		return 0, err
	}
	if job == nil {
		return 0, errors.New("cron: 任务回调不能为空")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	t := &task{
		id:       s.nextID,
		interval: spec.every,
		job:      job,
		stop:     make(chan struct{}),
	}
	if spec.every <= 0 {
		t.spec = spec
	}
	s.tasks[t.id] = t
	if s.running {
		s.startTaskLocked(t)
	}
	return t.id, nil
}

// add 注册任务，运行中则立即启动它。
func (s *Scheduler) add(interval time.Duration, once bool, job func()) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	t := &task{
		id:       s.nextID,
		interval: interval,
		once:     once,
		job:      job,
		stop:     make(chan struct{}),
	}
	s.tasks[t.id] = t
	if s.running {
		s.startTaskLocked(t)
	}
	return t.id
}

// Remove 停止并移除指定 ID 的任务。
//
// 任务不存在时返回 false。Remove 会立即返回，不会等待正在执行的回调结束；
// 已经开始的回调会继续执行完成，但之后不会再触发新的执行。任务被移除后，
// 即使再次 Start 也不会恢复。
//
// 示例：
//
//	if scheduler.Remove(id) {
//		fmt.Println("任务已移除")
//	}
func (s *Scheduler) Remove(id int) bool {
	s.mu.Lock()
	t, ok := s.tasks[id]
	if !ok {
		s.mu.Unlock()
		return false
	}
	delete(s.tasks, id)
	s.stopTaskLocked(t)
	s.mu.Unlock()
	return true
}

// Start 启动调度器，并启动所有已注册但尚未运行的任务。
//
// 调度器已在运行时再次调用 Start 会返回 ErrAlreadyRunning。
// 调用 Stop 后可以再次调用 Start 恢复已注册的周期任务。
//
// 示例：
//
//	if err := scheduler.Start(); err != nil {
//		log.Println(err)
//	}
func (s *Scheduler) Start() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return ErrAlreadyRunning
	}
	s.running = true
	for _, t := range s.tasks {
		s.startTaskLocked(t)
	}
	return nil
}

// Stop 停止调度器：关闭所有任务的停止通道并等待任务 goroutine 退出。
//
// 已注册的周期任务会保留，再次调用 Start 时恢复运行；尚未触发的一次性
// 任务会在再次 Start 后重新开始倒计时。调度器未启动时调用 Stop 直接
// 返回 nil，因此 Stop 可以安全地重复调用。
//
// 注意：Stop 会等待任务 goroutine 退出，不要在任务回调中调用 Stop，
// 否则会因等待自身而阻塞。
//
// 示例：
//
//	if err := scheduler.Stop(); err != nil {
//		log.Println(err)
//	}
func (s *Scheduler) Stop() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = false
	for _, t := range s.tasks {
		s.stopTaskLocked(t)
	}
	s.mu.Unlock()

	s.wg.Wait()
	return nil
}

// IsRunning 返回调度器当前是否处于运行状态。
//
// 示例：
//
//	if scheduler.IsRunning() {
//		fmt.Println("调度器正在运行")
//	}
func (s *Scheduler) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// Len 返回调度器中已注册的任务数量。
//
// 周期任务在 Stop 后仍会计入，再次 Start 会恢复运行；一次性任务触发后
// 会自动移除，不再计入。
//
// 示例：
//
//	fmt.Println(scheduler.Len())
func (s *Scheduler) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.tasks)
}

// startTaskLocked 为任务创建新一代停止通道并启动执行 goroutine，
// 调用方必须持有 s.mu。
func (s *Scheduler) startTaskLocked(t *task) {
	t.stop = make(chan struct{})
	t.stopped = false
	stop := t.stop
	s.wg.Add(1)
	go s.run(t, stop)
}

// stopTaskLocked 关闭任务当前这一代的停止通道，调用方必须持有 s.mu。
// 重复关闭同一代通道是安全的（只关闭一次）。
func (s *Scheduler) stopTaskLocked(t *task) {
	if t.stopped {
		return
	}
	t.stopped = true
	close(t.stop)
}

// run 是任务的执行循环，stop 是启动时捕获的停止通道。
func (s *Scheduler) run(t *task, stop <-chan struct{}) {
	defer s.wg.Done()

	if t.once {
		timer := time.NewTimer(t.interval)
		defer timer.Stop()
		select {
		case <-stop:
			return
		case <-timer.C:
		}
		s.call(t)
		s.forget(t)
		return
	}

	if t.spec != nil {
		s.runCron(t, stop)
		return
	}

	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.call(t)
		}
	}
}

// runCron 按 cron 表达式循环执行任务，每次触发后重新计算下一次时间。
func (s *Scheduler) runCron(t *task, stop <-chan struct{}) {
	for {
		next := t.spec.Next(time.Now())
		if next.IsZero() {
			return
		}
		timer := time.NewTimer(time.Until(next))
		select {
		case <-stop:
			timer.Stop()
			return
		case <-timer.C:
			s.call(t)
		}
	}
}

// call 执行任务回调；回调中的 panic 会被 recover，避免影响调度器和其它任务。
func (s *Scheduler) call(t *task) {
	defer func() {
		_ = recover()
	}()
	t.job()
}

// forget 把已执行完毕的一次性任务从调度器中移除。
func (s *Scheduler) forget(t *task) {
	s.mu.Lock()
	if current, ok := s.tasks[t.id]; ok && current == t {
		delete(s.tasks, t.id)
	}
	s.mu.Unlock()
}
