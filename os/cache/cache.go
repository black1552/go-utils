// Package cache 提供带过期时间的内存缓存。
package cache

import (
	"sync"
	"time"
)

// cacheItem 是 Cache 中存储的单个缓存项。
//
// expireAt 为零值时表示永不过期，否则为过期时刻。
type cacheItem struct {
	value    any       // 缓存值
	expireAt time.Time // 过期时刻，零值表示永不过期
}

// Cache 是带过期时间的内存缓存，并发安全。
//
// 能力与 GoFrame 的 gcache 内存缓存对应：
//   - 支持设置默认 TTL 与逐条 TTL，ttl <= 0 表示永不过期；
//   - 采用惰性过期：在 Get/Contains/Size/Keys/TTL 等读操作时清除或忽略已过期项；
//   - 零值 Cache 可直接使用，首次写入时惰性初始化，默认 TTL 为 0（永不过期）。
//
// 示例：
//
//	c := cache.New(5 * time.Minute)
//	c.Set("token", "abc123")            // 使用默认 TTL
//	c.Set("code", 1234, 30*time.Second) // 指定 TTL
//	value, ok := c.Get("token")
type Cache struct {
	mu         sync.RWMutex         // 保护 items 的读写锁
	items      map[string]cacheItem // 键值存储，零值时可惰性初始化
	defaultTTL time.Duration        // 默认过期时间，<= 0 表示永不过期
}

// New 创建一个内存缓存，可选参数 defaultTTL 指定默认过期时间。
//
// 未提供 defaultTTL 或 defaultTTL <= 0 时，缓存项默认永不过期。
//
// 示例：
//
//	c := cache.New(10 * time.Minute) // 默认 10 分钟过期
//	c2 := cache.New()                // 默认永不过期
func New(defaultTTL ...time.Duration) *Cache {
	var ttl time.Duration
	if len(defaultTTL) > 0 {
		ttl = defaultTTL[0]
	}
	return &Cache{
		items:      make(map[string]cacheItem),
		defaultTTL: ttl,
	}
}

// Set 写入一个缓存项，可选参数 ttl 指定过期时间。
//
// 未提供 ttl 时使用缓存的默认 TTL；ttl <= 0 时表示该缓存项永不过期。
// 键已存在时直接覆盖原值与过期时间。
//
// 示例：
//
//	c.Set("user", "张三")                    // 使用默认 TTL
//	c.Set("user", "张三", 0)                 // 永不过期
//	c.Set("user", "张三", 2*time.Minute)     // 2 分钟后过期
func (c *Cache) Set(key string, value any, ttl ...time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.initLocked()
	c.items[key] = cacheItem{
		value:    value,
		expireAt: expireAt(time.Now(), c.resolveTTL(ttl)),
	}
}

// SetIfNotExist 仅在键不存在或已过期时写入缓存，返回是否写入成功。
//
// 键存在且未过期时不写入并返回 false；未提供 ttl 时使用默认 TTL，ttl <= 0 表示永不过期。
//
// 示例：
//
//	ok := c.SetIfNotExist("lock", "owner-1", time.Minute) // 首次返回 true
//	ok = c.SetIfNotExist("lock", "owner-2", time.Minute)  // 已存在返回 false
func (c *Cache) SetIfNotExist(key string, value any, ttl ...time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.initLocked()
	now := time.Now()
	if _, ok := c.itemLocked(key, now); ok {
		return false
	}
	c.items[key] = cacheItem{
		value:    value,
		expireAt: expireAt(now, c.resolveTTL(ttl)),
	}
	return true
}

// Get 读取一个缓存项，返回缓存值与是否存在。
//
// 键不存在或已过期时返回 (nil, false)，已过期的缓存项会被同时清除。
//
// 示例：
//
//	value, ok := c.Get("user")
//	if ok {
//		fmt.Println(value)
//	}
func (c *Cache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.itemLocked(key, time.Now())
	if !ok {
		return nil, false
	}
	return item.value, true
}

// GetOrSet 读取一个缓存项，不存在或已过期时写入给定值并返回。
//
// 键存在且未过期时返回原有值，否则写入 value 后返回 value；
// 未提供 ttl 时使用默认 TTL，ttl <= 0 表示永不过期。
//
// 示例：
//
//	value := c.GetOrSet("config", loadConfig(), time.Minute) // 首次写入，之后返回缓存值
func (c *Cache) GetOrSet(key string, value any, ttl ...time.Duration) any {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.initLocked()
	now := time.Now()
	if item, ok := c.itemLocked(key, now); ok {
		return item.value
	}
	c.items[key] = cacheItem{
		value:    value,
		expireAt: expireAt(now, c.resolveTTL(ttl)),
	}
	return value
}

// Remove 删除一个缓存项，键不存在时静默忽略。
//
// 示例：
//
//	c.Remove("user")
func (c *Cache) Remove(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}

// Contains 判断键是否存在且未过期。
//
// 已过期的缓存项会被同时清除。
//
// 示例：
//
//	ok := c.Contains("user") // 存在且未过期时返回 true
func (c *Cache) Contains(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, ok := c.itemLocked(key, time.Now())
	return ok
}

// Size 返回当前未过期的缓存项数量，已过期项会被同时清除。
//
// 示例：
//
//	n := c.Size() // 当前有效缓存项个数
func (c *Cache) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.purgeLocked(time.Now())
	return len(c.items)
}

// Keys 返回当前所有未过期缓存项的键，已过期项会被同时清除。
//
// 返回的切片为键的副本，顺序不固定，修改它不会影响缓存。
//
// 示例：
//
//	keys := c.Keys() // 例如 []string{"user", "token"}
func (c *Cache) Keys() []string {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.purgeLocked(time.Now())
	keys := make([]string, 0, len(c.items))
	for key := range c.items {
		keys = append(keys, key)
	}
	return keys
}

// Clear 清空缓存中的全部缓存项。
//
// 示例：
//
//	c.Clear() // 清空后 Size() 返回 0
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]cacheItem)
}

// SetExpire 修改一个已存在缓存项的过期时间，返回是否修改成功。
//
// 键不存在或已过期时返回 false；ttl <= 0 表示改为永不过期。
//
// 示例：
//
//	ok := c.SetExpire("user", time.Hour) // 键存在时返回 true
//	ok = c.SetExpire("user", 0)          // 改为永不过期
func (c *Cache) SetExpire(key string, ttl time.Duration) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	item, ok := c.itemLocked(key, now)
	if !ok {
		return false
	}
	item.expireAt = expireAt(now, ttl)
	c.items[key] = item
	return true
}

// TTL 返回一个缓存项的剩余过期时间与是否存在。
//
// 键不存在或已过期时返回 (0, false)；永不过期的键返回 (0, true)。
//
// 示例：
//
//	remaining, ok := c.TTL("user") // 永不过期时 remaining 为 0、ok 为 true
func (c *Cache) TTL(key string) (time.Duration, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	item, ok := c.itemLocked(key, now)
	if !ok {
		return 0, false
	}
	if item.expireAt.IsZero() {
		return 0, true
	}
	remaining := item.expireAt.Sub(now)
	if remaining <= 0 {
		delete(c.items, key)
		return 0, false
	}
	return remaining, true
}

// initLocked 惰性初始化内部 map，调用方必须已持有写锁。
func (c *Cache) initLocked() {
	if c.items == nil {
		c.items = make(map[string]cacheItem)
	}
}

// resolveTTL 计算实际使用的 TTL：优先取 ttl 的第一个值，否则使用默认 TTL。
func (c *Cache) resolveTTL(ttl []time.Duration) time.Duration {
	if len(ttl) > 0 {
		return ttl[0]
	}
	return c.defaultTTL
}

// itemLocked 读取一个未过期的缓存项，已过期项会被删除。
//
// 调用方必须已持有写锁。
func (c *Cache) itemLocked(key string, now time.Time) (cacheItem, bool) {
	item, ok := c.items[key]
	if !ok {
		return cacheItem{}, false
	}
	if item.expired(now) {
		delete(c.items, key)
		return cacheItem{}, false
	}
	return item, true
}

// purgeLocked 清除所有已过期的缓存项，调用方必须已持有写锁。
func (c *Cache) purgeLocked(now time.Time) {
	for key, item := range c.items {
		if item.expired(now) {
			delete(c.items, key)
		}
	}
}

// expired 判断缓存项在给定时刻是否已过期，永不过期项始终返回 false。
func (it cacheItem) expired(now time.Time) bool {
	return !it.expireAt.IsZero() && !now.Before(it.expireAt)
}

// expireAt 由当前时刻与 TTL 计算过期时刻，ttl <= 0 时返回零值表示永不过期。
func expireAt(now time.Time, ttl time.Duration) time.Time {
	if ttl <= 0 {
		return time.Time{}
	}
	return now.Add(ttl)
}
