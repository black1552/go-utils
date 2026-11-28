// Package fsnotify 提供基于轮询的文件变更监听。
//
// 标准库没有提供跨平台的内核文件事件接口（如 Linux 的 inotify），因此
// 本包采用 mtime 与文件大小的轮询比较实现监听：Start 启动一个后台
// goroutine，每个 interval 检查一次已监听的路径，文件新增、修改（mtime
// 或大小变化）、删除时通过 Events 推送 Event。轮询开销与监听路径数量
// 成正比，事件延迟最多约一个 interval；若文件内容改变但 mtime 与大小都
// 未变化，则不会产生 write 事件。
//
// Add 可以监听单个文件，也可以监听目录；监听目录时只关注该目录下的
// 直接子文件，不递归子目录，子目录本身不产生事件。被监听的路径被删除
// 后会自动从监听列表移除并产生 remove 事件，需要重新 Add 才能继续监听。
//
// 示例：
//
//	w := fsnotify.New(200 * time.Millisecond)
//	defer w.Stop()
//	if err := w.Add("config"); err != nil {
//		log.Fatal(err)
//	}
//	w.Start()
//	select {
//	case ev := <-w.Events():
//		fmt.Println(ev.Op, ev.Path)
//	case <-time.After(time.Second):
//	}
package fsnotify

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	// defaultInterval 是 New 在 interval <= 0 时使用的默认轮询间隔。
	defaultInterval = 200 * time.Millisecond
	// eventBufferSize 是事件通道的缓冲大小。
	eventBufferSize = 64
)

// Event 表示一次文件变更事件。
//
// Path 为发生变更的文件路径，使用 Add 时传入的路径风格（目录下的事件
// 通过 filepath.Join 拼接）；Op 取值为 OpCreate、OpWrite、OpRemove。
//
// 示例：
//
//	ev := fsnotify.Event{Path: "config/app.yaml", Op: fsnotify.OpWrite}
type Event struct {
	Path string // 发生变更的文件路径
	Op   string // 操作类型：create、write、remove
}

// 事件操作类型，与 Event.Op 对应。
//
// 示例：
//
//	if ev.Op == fsnotify.OpWrite {
//		fmt.Println("文件内容已修改")
//	}
const (
	// OpCreate 表示文件被新增。
	OpCreate = "create"
	// OpWrite 表示文件被修改，即 mtime 或大小发生变化。
	OpWrite = "write"
	// OpRemove 表示文件被删除。
	OpRemove = "remove"
)

// Watcher 是轮询式文件变更监听器，由 New 创建。
//
// Watcher 的方法可以并发调用。Start 启动后台轮询 goroutine，Stop 停止
// 并等待该 goroutine 退出；Stop 是幂等的，停止后不能重新启动。Events
// 返回的通道不会关闭，停止后读取方应改用超时或其它退出条件，不能依赖
// range 结束。事件通道带缓冲，缓冲满时新事件会被丢弃，调用方应持续消费。
//
// 示例：
//
//	w := fsnotify.New(200 * time.Millisecond)
//	defer w.Stop()
//	w.Start()
type Watcher struct {
	interval time.Duration // 轮询间隔
	events   chan Event    // 事件通道，在整个生命周期内不关闭

	mu       sync.Mutex              // 保护以下字段
	targets  map[string]*watchTarget // 已监听的路径，键为 filepath.Clean 后的路径
	started  bool                    // 后台 goroutine 是否已启动
	stopped  bool                    // 是否已停止
	stop     chan struct{}           // 停止信号
	done     chan struct{}           // 后台 goroutine 退出信号
	stopOnce sync.Once               // 保证停止逻辑只执行一次
}

// watchTarget 记录单个监听路径的轮询状态。
type watchTarget struct {
	path  string               // 规范化后的监听路径
	isDir bool                 // 是否为目录
	state fileState            // 文件自身的状态，目录时记录目录本身的状态
	files map[string]fileState // 目录下直接子文件的状态，仅 isDir 为 true 时使用
}

// fileState 记录用于判断变更的文件元信息。
type fileState struct {
	modTime time.Time // 最后修改时间
	size    int64     // 文件大小
}

// New 创建 Watcher，interval 为轮询间隔。
//
// interval 小于等于 0 时使用默认值 200ms。New 只做初始化，不访问文件
// 系统，也不启动后台 goroutine；需要调用 Start 才开始监听。
//
// 示例：
//
//	w := fsnotify.New(200 * time.Millisecond)
//	defer w.Stop()
func New(interval time.Duration) *Watcher {
	if interval <= 0 {
		interval = defaultInterval
	}
	return &Watcher{
		interval: interval,
		events:   make(chan Event, eventBufferSize),
		targets:  make(map[string]*watchTarget),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

// Add 开始监听 path 并记录当前状态，path 必须是已存在的文件或目录。
//
// 重复 Add 同一路径会以最新状态覆盖原有快照并返回 nil。监听目录时只
// 关注直接子文件，不递归子目录。监听器停止后调用 Add 返回错误。
//
// 示例：
//
//	if err := w.Add("config"); err != nil {
//		log.Fatal(err)
//	}
func (w *Watcher) Add(path string) error {
	if w == nil {
		return errors.New("fsnotify: 监听器未初始化")
	}
	if path == "" {
		return errors.New("监听路径不能为空")
	}
	clean := filepath.Clean(path)
	info, err := os.Stat(clean)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("监听路径 %q 不存在: %w", clean, err)
		}
		return fmt.Errorf("读取监听路径 %q 的信息失败: %w", clean, err)
	}
	target := &watchTarget{path: clean, isDir: info.IsDir(), state: stateOf(info)}
	if info.IsDir() {
		files, err := scanDir(clean)
		if err != nil {
			return err
		}
		target.files = files
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return errors.New("fsnotify: 监听器已停止，无法添加监听路径")
	}
	w.targets[clean] = target
	return nil
}

// Remove 停止监听 path。
//
// 未监听的路径会被忽略。Remove 可以在监听器运行期间调用，不影响其它
// 已监听的路径，也不会为被移除的监听路径产生事件；事件通道中已经推送
// 的事件仍然可以被读取。
//
// 示例：
//
//	w.Remove("config/app.yaml")
func (w *Watcher) Remove(path string) {
	if w == nil || path == "" {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.targets, filepath.Clean(path))
}

// Start 启动后台轮询 goroutine。
//
// 重复调用 Start 只有第一次生效；Stop 之后再调用 Start 不会重新启动。
// 可以先用 Add 添加路径再 Start，也可以在 Start 之后继续 Add。
//
// 示例：
//
//	w.Start()
//	defer w.Stop()
func (w *Watcher) Start() {
	if w == nil {
		return
	}
	w.mu.Lock()
	if w.started || w.stopped {
		w.mu.Unlock()
		return
	}
	w.started = true
	w.mu.Unlock()
	go w.loop()
}

// Stop 停止后台轮询 goroutine 并等待其退出。
//
// Stop 是幂等的，可以重复或并发调用；未调用 Start 时调用 Stop 也不会
// 阻塞，并且此后 Start 不再生效。Stop 不会关闭 Events 返回的通道，通道
// 中停止前已缓冲的事件仍可读出，但停止后不会再产生新事件。
//
// 示例：
//
//	w.Stop()
//	w.Stop() // 重复调用也不会 panic
func (w *Watcher) Stop() {
	if w == nil {
		return
	}
	w.stopOnce.Do(func() {
		w.mu.Lock()
		w.stopped = true
		started := w.started
		w.mu.Unlock()

		close(w.stop)
		if started {
			<-w.done
		}
	})
}

// Events 返回只读的事件通道。
//
// 通道在整个生命周期内有效，Stop 不会关闭它，因此停止后不能依赖 range
// 结束，应改用超时或其它退出条件。通道带缓冲，缓冲满时轮询产生的新事件
// 会被丢弃。
//
// 示例：
//
//	select {
//	case ev := <-w.Events():
//		fmt.Println(ev.Op, ev.Path)
//	case <-time.After(time.Second):
//	}
func (w *Watcher) Events() <-chan Event {
	if w == nil {
		return nil
	}
	return w.events
}

// loop 是后台轮询循环，收到停止信号或 done 关闭时退出。
func (w *Watcher) loop() {
	defer close(w.done)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-w.stop:
			return
		case <-ticker.C:
			w.poll()
		}
	}
}

// poll 按路径排序依次检查所有监听目标，保证事件顺序稳定。
func (w *Watcher) poll() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.stopped {
		return
	}
	paths := make([]string, 0, len(w.targets))
	for p := range w.targets {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	for _, p := range paths {
		target, ok := w.targets[p]
		if !ok {
			continue
		}
		if w.pollTarget(target) {
			delete(w.targets, p)
		}
	}
}

// pollTarget 检查单个监听目标并推送事件，路径已消失时返回 true。
func (w *Watcher) pollTarget(target *watchTarget) bool {
	info, err := os.Stat(target.path)
	if err != nil {
		if os.IsNotExist(err) {
			w.emit(Event{Path: target.path, Op: OpRemove})
			return true
		}
		return false
	}
	if info.IsDir() != target.isDir {
		// 路径类型在监听期间发生变化，按删除处理并停止监听。
		w.emit(Event{Path: target.path, Op: OpRemove})
		return true
	}
	if !target.isDir {
		state := stateOf(info)
		if changed(target.state, state) {
			target.state = state
			w.emit(Event{Path: target.path, Op: OpWrite})
		}
		return false
	}

	files, err := scanDir(target.path)
	if err != nil {
		return false
	}
	for _, name := range sortedNames(files) {
		path := filepath.Join(target.path, name)
		old, ok := target.files[name]
		switch {
		case !ok:
			w.emit(Event{Path: path, Op: OpCreate})
		case changed(old, files[name]):
			w.emit(Event{Path: path, Op: OpWrite})
		}
	}
	for _, name := range sortedNames(target.files) {
		if _, ok := files[name]; !ok {
			w.emit(Event{Path: filepath.Join(target.path, name), Op: OpRemove})
		}
	}
	target.files = files
	return false
}

// emit 尝试推送事件，通道缓冲已满时丢弃，避免阻塞轮询 goroutine。
func (w *Watcher) emit(ev Event) {
	select {
	case w.events <- ev:
	default:
	}
}

// scanDir 返回目录下直接子文件的状态快照，忽略子目录。
func scanDir(dir string) (map[string]fileState, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取监听目录 %q 失败: %w", dir, err)
	}
	files := make(map[string]fileState, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files[entry.Name()] = stateOf(info)
	}
	return files, nil
}

// stateOf 提取文件用于变更比较的元信息。
func stateOf(info fs.FileInfo) fileState {
	return fileState{modTime: info.ModTime(), size: info.Size()}
}

// changed 判断两个文件状态之间 mtime 或大小是否发生变化。
func changed(old, current fileState) bool {
	return old.size != current.size || !old.modTime.Equal(current.modTime)
}

// sortedNames 返回状态表中的文件名并排序，保证事件顺序稳定。
func sortedNames(files map[string]fileState) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
