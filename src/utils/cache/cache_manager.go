package cache

import (
	"context"
	"sync"
	"time"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
)

type CacheManager[T any] struct {
	items             map[string]*CacheEntry[T]
	lock              sync.Mutex
	defaultExpireTime time.Time
}

func CreateNewCacheManager[T any](t time.Time) *CacheManager[T] {
	return &CacheManager[T]{
		items:             make(map[string]*CacheEntry[T]),
		defaultExpireTime: t,
	}
}

func (c *CacheManager[T]) RunBackgroundCleaner(ctx context.Context) {

	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:

			c.lock.Lock()

			for k := range c.items {
				if c.items[k].IsExpired() {
					c.RemoveItem(k)
				}
			}
			c.lock.Unlock()
		}
		ticker.Reset(1 * time.Hour)
	}
}

func (c *CacheManager[T]) GetItemByKey(k string) (T, error) {
	c.lock.Lock()
	defer c.lock.Unlock()

	item, ok := c.items[k]

	if !ok || item.IsExpired() {
		var empty T
		return empty, globalerrors.ERR_CACHE_OUTDATED
	}

	return item.GetVal(), nil
}

func (c *CacheManager[T]) RemoveItem(k string) {
	c.lock.Lock()
	defer c.lock.Unlock()

	if c.keyExists(k) {
		return
	}

	delete(c.items, k)
}

func (c *CacheManager[T]) CreateOrUpdateItem(k string, item T) {

	c.lock.Lock()
	defer c.lock.Unlock()

	entry := CreateNewCacheEntry[T](item, c.defaultExpireTime)
	c.items[k] = entry
}

func (c *CacheManager[T]) keyExists(k string) bool {
	_, ok := c.items[k]
	return ok
}
