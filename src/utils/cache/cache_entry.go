package cache

import "time"

type CacheEntry[T any] struct {
	val    T
	expire time.Time
}

func CreateNewCacheEntry[T any](item T, expire time.Time) *CacheEntry[T] {
	return &CacheEntry[T]{
		val:    item,
		expire: expire,
	}
}

func (c *CacheEntry[T]) GetVal() T {
	return c.val
}

func (c *CacheEntry[T]) IsExpired() bool {
	return time.Now().After(c.expire)
}
