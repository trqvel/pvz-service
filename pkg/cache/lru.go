package cache

import (
	"container/list"
	"sync"
	"time"
)

type lruItem[K comparable, V any] struct {
	key      K
	val      V
	expireAt time.Time
	elem     *list.Element
}

type lruCache[K comparable, V any] struct {
	mu              sync.Mutex
	capacity        int
	defaultTTL      time.Duration
	cleanupInterval time.Duration
	ll              *list.List
	items           map[K]*lruItem[K, V]
	stop            chan struct{}
}

func NewLRU[K comparable, V any](cfg Config) Cache[K, V] {
	if cfg.CleanupInterval <= 0 {
		cfg.CleanupInterval = time.Second
	}
	c := &lruCache[K, V]{
		capacity:        cfg.Capacity,
		defaultTTL:      cfg.DefaultTTL,
		cleanupInterval: cfg.CleanupInterval,
		ll:              list.New(),
		items:           make(map[K]*lruItem[K, V]),
		stop:            make(chan struct{}),
	}
	go c.janitor()
	return c
}

func (c *lruCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	if !it.expireAt.IsZero() && time.Now().After(it.expireAt) {
		c.remove(it)
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(it.elem)
	return it.val, true
}

func (c *lruCache[K, V]) Set(key K, val V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if it, ok := c.items[key]; ok {
		it.val = val
		it.expireAt = c.expiryFrom(ttl)
		c.ll.MoveToFront(it.elem)
		return
	}
	it := &lruItem[K, V]{key: key, val: val, expireAt: c.expiryFrom(ttl)}
	it.elem = c.ll.PushFront(it)
	c.items[key] = it
	c.evictIfNeeded()
}

func (c *lruCache[K, V]) Del(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if it, ok := c.items[key]; ok {
		c.remove(it)
	}
}

func (c *lruCache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func (c *lruCache[K, V]) Close() {
	c.mu.Lock()
	select {
	case <-c.stop:
	default:
		close(c.stop)
	}
	c.mu.Unlock()
}

func (c *lruCache[K, V]) remove(it *lruItem[K, V]) {
	c.ll.Remove(it.elem)
	delete(c.items, it.key)
}

func (c *lruCache[K, V]) evictIfNeeded() {
	if c.capacity <= 0 {
		return
	}
	for len(c.items) > c.capacity {
		back := c.ll.Back()
		if back == nil {
			return
		}
		it := back.Value.(*lruItem[K, V])
		c.remove(it)
	}
}

func (c *lruCache[K, V]) expiryFrom(ttl time.Duration) time.Time {
	if ttl <= 0 {
		ttl = c.defaultTTL
	}
	if ttl <= 0 {
		return time.Time{}
	}
	return time.Now().Add(ttl)
}

func (c *lruCache[K, V]) janitor() {
	t := time.NewTicker(c.cleanupInterval)
	defer t.Stop()
	for {
		select {
		case <-c.stop:
			return
		case <-t.C:
			c.mu.Lock()
			now := time.Now()
			for _, it := range c.items {
				if !it.expireAt.IsZero() && now.After(it.expireAt) {
					c.remove(it)
				}
			}
			c.mu.Unlock()
		}
	}
}
