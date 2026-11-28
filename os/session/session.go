// Package session 基于标准库提供内存会话管理能力，
// 支持自定义空闲过期时间、滑动过期以及过期会话的惰性清理。
//
// 会话数据保存在进程内存中，进程重启后全部丢失，适用于单机场景。
// Manager 的所有方法都是并发安全的。
//
// 示例：
//
//	manager := session.New(10 * time.Minute)
//	id, err := manager.Create()
//	manager.Set(id, "uid", 1001)
package session

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// defaultTimeout 是 New 未指定有效超时时间时使用的默认空闲过期时间。
const defaultTimeout = 30 * time.Minute

// randomIDBytes 是随机会话 ID 使用的随机字节数，编码后为 32 位十六进制字符。
const randomIDBytes = 16

// session 是单个会话的内部表示，保存键值数据与绝对过期时间。
type session struct {
	data      map[string]any
	expiresAt time.Time
}

// Manager 是内存会话管理器，负责创建、读取、更新和删除会话。
//
// Manager 内部使用互斥锁保护会话集合，可以被多个 goroutine 并发使用；
// Manager 内含互斥锁并共享内部会话集合，复制后会得到两把独立的锁，因此
// 请始终通过同一个 *Manager 操作会话，不要复制 Manager。
//
// 示例：
//
//	manager := session.New()
//	id, err := manager.Create("user-1001")
type Manager struct {
	mu       sync.Mutex
	sessions map[string]*session
	timeout  time.Duration
}

// New 创建一个会话管理器，timeout 表示会话的空闲过期时间。
//
// 未传入 timeout 或传入的第一个值不大于 0 时使用默认值 30 分钟；
// 传入多个 timeout 时只使用第一个。所有会话共享该空闲时间。
//
// 示例：
//
//	manager := session.New(10 * time.Minute)
func New(timeout ...time.Duration) *Manager {
	idle := defaultTimeout
	if len(timeout) > 0 && timeout[0] > 0 {
		idle = timeout[0]
	}
	return &Manager{
		sessions: make(map[string]*session),
		timeout:  idle,
	}
}

// Create 创建一个新的空会话并返回其 ID。
//
// 未传 id 或传入空字符串时，使用 crypto/rand 生成的 32 位十六进制随机 ID；
// 传入 id 时直接使用该值，若同 ID 的会话已存在则覆盖为新的空会话。
// 随机 ID 生成失败时返回错误，此时不会创建会话。
//
// 示例：
//
//	id, err := manager.Create()
//	customID, err := manager.Create("user-1001")
func (m *Manager) Create(id ...string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sid := ""
	if len(id) > 0 {
		sid = id[0]
	}
	if sid == "" {
		// 随机 ID 理论上可能重复，命中已有会话时重新生成，避免误覆盖。
		for {
			generated, err := randomID()
			if err != nil {
				return "", err
			}
			if _, exists := m.sessions[generated]; !exists {
				sid = generated
				break
			}
		}
	}
	m.sessions[sid] = &session{
		data:      make(map[string]any),
		expiresAt: time.Now().Add(m.timeout),
	}
	return sid, nil
}

// Get 返回指定会话的键值数据。
//
// 会话不存在或已过期时返回 nil 和 false；过期会话会在本次访问中被删除。
// 读取成功会刷新会话的过期时间（滑动过期）。返回的 map 是会话内部的数据
// 集合，直接修改会影响后续读取；若需并发修改返回值，请调用方自行加锁。
//
// 示例：
//
//	data, ok := manager.Get(id)
func (m *Manager) Get(id string) (map[string]any, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, ok := m.lookup(id, true)
	if !ok {
		return nil, false
	}
	return current.data, true
}

// Set 设置会话中指定键的值。
//
// 会话不存在或已过期时返回 false，过期会话会被删除；设置成功会刷新会话的
// 过期时间并返回 true。key 为空字符串时同样可以正常存取。
//
// 示例：
//
//	ok := manager.Set(id, "uid", 1001)
func (m *Manager) Set(id, key string, value any) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, ok := m.lookup(id, true)
	if !ok {
		return false
	}
	current.data[key] = value
	return true
}

// Remove 删除指定 ID 的会话。
//
// 会话不存在或已过期时不做任何处理，不会触发 panic。
//
// 示例：
//
//	manager.Remove(id)
func (m *Manager) Remove(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.sessions, id)
}

// Exists 判断指定会话是否存在且未过期。
//
// 判断过程中会清理已过期的会话，并刷新有效会话的过期时间，因此与 Get、Set
// 一样属于对会话的访问。
//
// 示例：
//
//	if manager.Exists(id) {
//		// 会话有效
//	}
func (m *Manager) Exists(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, ok := m.lookup(id, true)
	return ok
}

// Size 返回当前有效会话的数量。
//
// 统计前会惰性清理所有已过期的会话，因此返回值不包含过期会话。
//
// 示例：
//
//	count := manager.Size()
func (m *Manager) Size() int {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for id, current := range m.sessions {
		if !now.Before(current.expiresAt) {
			delete(m.sessions, id)
		}
	}
	return len(m.sessions)
}

// Clear 删除所有会话并释放其数据。
//
// 示例：
//
//	manager.Clear()
func (m *Manager) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.sessions = make(map[string]*session)
}

// lookup 在已加锁的前提下查找会话；refresh 为 true 且会话有效时刷新过期时间。
// 会话已过期时立即删除并返回 false，实现惰性清理。
func (m *Manager) lookup(id string, refresh bool) (*session, bool) {
	current, ok := m.sessions[id]
	if !ok {
		return nil, false
	}
	now := time.Now()
	if !now.Before(current.expiresAt) {
		delete(m.sessions, id)
		return nil, false
	}
	if refresh {
		current.expiresAt = now.Add(m.timeout)
	}
	return current, true
}

// randomID 使用 crypto/rand 生成随机字节并编码为小写十六进制字符串。
func randomID() (string, error) {
	buffer := make([]byte, randomIDBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("session: 生成随机会话 ID 失败: %w", err)
	}
	return hex.EncodeToString(buffer), nil
}
