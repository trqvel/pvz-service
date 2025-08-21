package cache

import "time"

type Cache[K comparable, V any] interface {
	Get(key K) (V, bool)
	Set(key K, val V, ttl time.Duration)
	Del(key K)
	Len() int
	Close()
}

type Config struct {
	Capacity        int
	DefaultTTL      time.Duration
	CleanupInterval time.Duration
}
