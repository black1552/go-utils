package rpool

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sync"
	"time"
)

// errPoolClosed 表示协程池已关闭。
var errPoolClosed = errors.New("rpool: 协程池已关闭")

// Add 向协程池添加一个异步任务。
//
// 协程池已关闭时返回错误；任务会加入队列并按需创建 worker 执行。
//
// 示例：
//
//	err := pool.Add(context.Background(), func(ctx context.Context) {
//		fmt.Println("hello")
//	})
func (p *Pool) Add(ctx context.Context, f Func) error {
	if p.closed.Load() {
		return errPoolClosed
	}
	p.queue.pushFront(&poolItem{ctx: ctx, fn: f})
	p.checkAndForkNewGoroutineWorker()
	return nil
}

// AddWithRecover 向协程池添加任务，并在任务 panic 时调用 recoverFunc。
//
// recoverFunc 为 nil 时忽略 panic，worker 会继续处理后续任务。
//
// 示例：
//
//	err := pool.AddWithRecover(context.Background(),
//		func(ctx context.Context) { panic("boom") },
//		func(ctx context.Context, err error) { fmt.Println(err) },
//	)
func (p *Pool) AddWithRecover(ctx context.Context, userFunc Func, recoverFunc RecoverFunc) error {
	return p.Add(ctx, func(ctx context.Context) {
		defer func() {
			if exception := recover(); exception != nil {
				if recoverFunc == nil {
					return
				}
				if err, ok := exception.(error); ok {
					recoverFunc(ctx, err)
					return
				}
				recoverFunc(ctx, fmt.Errorf("%+v", exception))
			}
		}()
		userFunc(ctx)
	})
}

// Cap 返回协程池的最大协程数，-1 表示不限制。
//
// 示例：
//
//	limit := pool.Cap()
func (p *Pool) Cap() int {
	return int(p.limit.Load())
}

// SetCap 修改最大协程数并返回修改前的值。
//
// cap 小于等于 0 时表示不限制。修改后由 supervisor 逐步调整 worker 数量。
//
// 示例：
//
//	old := pool.SetCap(20)
func (p *Pool) SetCap(cap int) int {
	if cap <= 0 {
		cap = -1
	}
	oldCap := int(p.limit.Swap(int64(cap)))
	if cap != oldCap {
		p.limitChanged.Store(true)
	}
	return oldCap
}

// Size 返回当前运行的协程数。
//
// 示例：
//
//	fmt.Println(pool.Size())
func (p *Pool) Size() int {
	return int(p.count.Load())
}

// Jobs 返回当前排队等待执行的任务数（不含正在执行的任务）。
//
// 示例：
//
//	fmt.Println(pool.Jobs())
func (p *Pool) Jobs() int {
	return p.queue.size()
}

// ClearJobs 清空所有排队任务并返回清理数量。
//
// 正在执行的任务不受影响。
//
// 示例：
//
//	count := pool.ClearJobs()
func (p *Pool) ClearJobs() (count int) {
	return p.queue.clear()
}

// Pause 暂停协程池：不再启动新的 worker，任务继续排队。
//
// 协程池已关闭时返回 false。
//
// 示例：
//
//	pool.Pause()
func (p *Pool) Pause() bool {
	if p.IsClosed() {
		return false
	}
	if !p.paused.Swap(true) {
		p.stopSupervisor()
	}
	return true
}

// IsPaused 返回协程池是否已暂停。
//
// 示例：
//
//	if pool.IsPaused() {
//		pool.Resume()
//	}
func (p *Pool) IsPaused() bool {
	return p.paused.Load()
}

// Resume 恢复协程池，继续处理排队任务。
//
// 协程池已关闭时返回 false。
//
// 示例：
//
//	pool.Resume()
func (p *Pool) Resume() bool {
	if p.IsClosed() {
		return false
	}
	if p.paused.Swap(false) {
		p.startSupervisor()
	}
	return true
}

// IsClosed 返回协程池是否已关闭。
//
// 示例：
//
//	if pool.IsClosed() {
//		fmt.Println("已关闭")
//	}
func (p *Pool) IsClosed() bool {
	return p.closed.Load()
}

// Close 关闭协程池，停止 supervisor 并让 worker 退出。
//
// 已排队但未执行的任务不会继续执行；重复调用是安全的。
//
// 示例：
//
//	pool.Close()
func (p *Pool) Close() {
	if p.closed.CompareAndSwap(false, true) {
		p.stopSupervisor()
	}
}

// checkAndForkNewGoroutineWorker 在未暂停且未达到上限时创建一个 worker。
func (p *Pool) checkAndForkNewGoroutineWorker() {
	if p.paused.Load() {
		return
	}
	for {
		n := p.count.Load()
		limit := p.limit.Load()
		if limit != -1 && n >= limit {
			return
		}
		if p.count.CompareAndSwap(n, n+1) {
			break
		}
	}
	go p.asynchronousWorker()
}

// asynchronousWorker 是 worker 主循环：逐个执行队列任务，队列为空或池暂停时退出。
func (p *Pool) asynchronousWorker() {
	addVal := int64(-1)
	defer func() { p.count.Add(addVal) }()

	for !p.closed.Load() {
		if p.paused.Load() {
			return
		}
		item := p.queue.popBack()
		if item == nil {
			return
		}
		// 取出任务后再次检查暂停，避免暂停后仍开始执行。
		if p.paused.Load() {
			p.queue.pushBack(item)
			return
		}

		item.fn(item.ctx)

		// 容量调小后，多余的 worker 在完成任务后退出。
		n := p.count.Load()
		if limit := p.limit.Load(); limit > 0 && n > limit && p.count.CompareAndSwap(n, n-1) {
			addVal = 0
			return
		}
	}
}

// supervisor 检查队列并在需要时补充 worker，同时处理动态容量调整。
func (p *Pool) supervisor(ctx context.Context) {
	if p.IsClosed() || p.IsPaused() {
		return
	}

	changed := p.limitChanged.Swap(false)
	if p.limitChanger != nil {
		if p.limitChanger(ctx, &p.limit) {
			changed = true
		}
		if v := p.limit.Load(); v <= 0 && v != -1 {
			p.limit.Store(-1)
			changed = true
		} else if v > int64(math.MaxInt) {
			p.limit.Store(int64(math.MaxInt))
			changed = true
		}
	}
	if !changed && p.count.Load() == 0 {
		changed = true
	}
	if !changed {
		return
	}

	size := p.queue.size()
	if size == 0 {
		return
	}
	limit := p.limit.Load()
	if limit == -1 {
		for i := 0; i < size; i++ {
			p.checkAndForkNewGoroutineWorker()
		}
		return
	}
	n := limit - p.count.Load()
	if n <= 0 {
		return
	}
	number := size
	if n < int64(number) {
		number = int(n)
	}
	for i := 0; i < number; i++ {
		p.checkAndForkNewGoroutineWorker()
	}
}

// startSupervisor 启动 supervisor 定时器。
func (p *Pool) startSupervisor() {
	p.supervisorMu.Lock()
	if p.supervisorRunning || p.closed.Load() {
		p.supervisorMu.Unlock()
		return
	}
	stop := make(chan struct{})
	p.supervisorStop = stop
	p.supervisorRunning = true
	p.supervisorMu.Unlock()

	go func() {
		for {
			delay := minSupervisorTimerDuration +
				time.Duration(rand.Int64N(int64(maxSupervisorTimerDuration-minSupervisorTimerDuration+1)))
			timer := time.NewTimer(delay)
			select {
			case <-stop:
				timer.Stop()
				return
			case <-timer.C:
				if p.closed.Load() {
					return
				}
				p.supervisor(context.Background())
			}
		}
	}()
}

// stopSupervisor 停止 supervisor 定时器。
func (p *Pool) stopSupervisor() {
	p.supervisorMu.Lock()
	defer p.supervisorMu.Unlock()
	if !p.supervisorRunning {
		return
	}
	close(p.supervisorStop)
	p.supervisorStop = nil
	p.supervisorRunning = false
}

// jobQueue 是并发安全的任务队列（FIFO：从队首插入、队尾取出）。
type jobQueue struct {
	mu   sync.Mutex
	list *list.List
}

// newJobQueue 创建一个空任务队列。
func newJobQueue() *jobQueue {
	return &jobQueue{list: list.New()}
}

// pushFront 把任务插入队首。
func (q *jobQueue) pushFront(item *poolItem) {
	q.mu.Lock()
	q.list.PushFront(item)
	q.mu.Unlock()
}

// pushBack 把任务放回队尾。
func (q *jobQueue) pushBack(item *poolItem) {
	q.mu.Lock()
	q.list.PushBack(item)
	q.mu.Unlock()
}

// popBack 从队尾取出任务，队列为空时返回 nil。
func (q *jobQueue) popBack() *poolItem {
	q.mu.Lock()
	defer q.mu.Unlock()
	element := q.list.Back()
	if element == nil {
		return nil
	}
	q.list.Remove(element)
	return element.Value.(*poolItem)
}

// size 返回队列长度。
func (q *jobQueue) size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.list.Len()
}

// clear 清空队列并返回清理数量。
func (q *jobQueue) clear() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	count := q.list.Len()
	q.list.Init()
	return count
}
