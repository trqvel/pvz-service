package cache

import (
	"container/list"
	"sync"
	"time"
)

type lfuEntry[K comparable, V any] struct {
	key      K
	val      V
	expireAt time.Time
	freq     int
	elem     *list.Element
}

type lfuCache[K comparable, V any] struct {
	mu              sync.Mutex
	capacity        int
	defaultTTL      time.Duration
	cleanupInterval time.Duration
	items           map[K]*lfuEntry[K, V]
	freqs           map[int]*list.List
	minFreq         int
	stop            chan struct{}
}

func NewLFU[K comparable, V any](cfg Config) Cache[K, V] {
	if cfg.CleanupInterval <= 0 {
		cfg.CleanupInterval = time.Second
	}
	c := &lfuCache[K, V]{
		capacity:        cfg.Capacity,
		defaultTTL:      cfg.DefaultTTL,
		cleanupInterval: cfg.CleanupInterval,
		items:           make(map[K]*lfuEntry[K, V]),
		freqs:           make(map[int]*list.List),
		minFreq:         0,
		stop:            make(chan struct{}),
	}
	go c.janitor()
	return c
}

func (c *lfuCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	if !e.expireAt.IsZero() && time.Now().After(e.expireAt) {
		c.remove(e)
		var zero V
		return zero, false
	}
	c.bump(e)
	return e.val, true
}

func (c *lfuCache[K, V]) Set(key K, val V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		e.val = val
		e.expireAt = c.expiryFrom(ttl)
		c.bump(e)
		return
	}
	if c.capacity > 0 && len(c.items) >= c.capacity {
		c.evict()
	}
	e := &lfuEntry[K, V]{key: key, val: val, expireAt: c.expiryFrom(ttl), freq: 1}
	l := c.freqs[1]
	if l == nil {
		l = list.New()
		c.freqs[1] = l
	}
	e.elem = l.PushFront(e)
	c.items[key] = e
	c.minFreq = 1
}

func (c *lfuCache[K, V]) Del(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e, ok := c.items[key]; ok {
		c.remove(e)
	}
}

func (c *lfuCache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

func (c *lfuCache[K, V]) Close() {
	c.mu.Lock()
	select {
	case <-c.stop:
	default:
		close(c.stop)
	}
	c.mu.Unlock()
}

func (c *lfuCache[K, V]) bump(e *lfuEntry[K, V]) {
	oldFreq := e.freq
	l := c.freqs[oldFreq]
	l.Remove(e.elem)
	if l.Len() == 0 {
		delete(c.freqs, oldFreq)
		if c.minFreq == oldFreq {
			c.minFreq++
		}
	}
	e.freq++
	nl := c.freqs[e.freq]
	if nl == nil {
		nl = list.New()
		c.freqs[e.freq] = nl
	}
	e.elem = nl.PushFront(e)
}

func (c *lfuCache[K, V]) evict() {
	l := c.freqs[c.minFreq]
	if l == nil {
		return
	}
	back := l.Back()
	if back == nil {
		return
	}
	e := back.Value.(*lfuEntry[K, V])
	l.Remove(back)
	delete(c.items, e.key)
	if l.Len() == 0 {
		delete(c.freqs, c.minFreq)
	}
}

func (c *lfuCache[K, V]) remove(e *lfuEntry[K, V]) {
	l := c.freqs[e.freq]
	if l != nil {
		l.Remove(e.elem)
		if l.Len() == 0 {
			delete(c.freqs, e.freq)
			if c.minFreq == e.freq {
				c.minFreq = 1
			}
		}
	}
	delete(c.items, e.key)
}

func (c *lfuCache[K, V]) expiryFrom(ttl time.Duration) time.Time {
	if ttl <= 0 {
		ttl = c.defaultTTL
	}
	if ttl <= 0 {
		return time.Time{}
	}
	return time.Now().Add(ttl)
}

func (c *lfuCache[K, V]) janitor() {
	t := time.NewTicker(c.cleanupInterval)
	defer t.Stop()
	for {
		select {
		case <-c.stop:
			return
		case <-t.C:
			c.mu.Lock()
			now := time.Now()
			for _, e := range c.items {
				if !e.expireAt.IsZero() && now.After(e.expireAt) {
					c.remove(e)
				}
			}
			c.mu.Unlock()
		}
	}
}
