package repo

import (
	"errors"
	"sync"
	"time"
)

// ErrNotFound mimics redis nil error
var ErrNotFound = errors.New("redis: nil")

type Cache interface {
	Get(key string) (interface{}, error)
	Set(key string, timeout time.Duration, value interface{}) error
}

type item struct {
	value      interface{}
	expiration int64
}

type simpleCache struct {
	items map[string]item
	mu    sync.RWMutex
}

func NewCache(cleanupInterval time.Duration) Cache {
	c := &simpleCache{
		items: make(map[string]item),
	}

	if cleanupInterval > 0 {
		go c.startBackgroundEviction(cleanupInterval)
	}

	return c
}

func (c *simpleCache) Get(key string) (interface{}, error) {
	c.mu.RLock()
	itm, found := c.items[key]
	c.mu.RUnlock()

	if !found {
		return nil, ErrNotFound
	}

	if itm.expiration > 0 && time.Now().UnixNano() > itm.expiration {
		c.mu.Lock()
		delete(c.items, key)
		c.mu.Unlock()
		return nil, ErrNotFound
	}

	return itm.value, nil
}

func (c *simpleCache) Set(key string, timeout time.Duration, value interface{}) error {
	var exp int64
	if timeout > 0 {
		exp = time.Now().Add(timeout).UnixNano()
	}

	c.mu.Lock()
	c.items[key] = item{
		value:      value,
		expiration: exp,
	}
	c.mu.Unlock()

	return nil
}

func (c *simpleCache) startBackgroundEviction(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		now := time.Now().UnixNano()

		c.mu.Lock()
		for key, itm := range c.items {
			if itm.expiration > 0 && now > itm.expiration {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}
