package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	CacheMap map[string]CacheEntry
	mu       sync.Mutex
	interval time.Duration
}

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		CacheMap: make(map[string]CacheEntry),
		interval: interval,
	}
	go c.reapLoop()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.CacheMap[key] = CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.CacheMap[key]
	if !ok {
		return nil, false
	}
	return entry.Val, true
}

func (c *Cache) reapLoop() {
	timer := time.NewTicker(c.interval)
	defer timer.Stop()
	for range timer.C {
		c.mu.Lock()

		for key := range c.CacheMap {
			life := time.Since(c.CacheMap[key].CreatedAt)
			if life > c.interval {
				delete(c.CacheMap, key)
			}
		}
		c.mu.Unlock()
	}
}
