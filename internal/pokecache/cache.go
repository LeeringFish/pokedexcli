package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries  map[string]cacheEntry
	mu       sync.Mutex
	ticker   *time.Ticker
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
	previous  string
	next      string
}

func NewCache(interval time.Duration) *Cache {
	cache := &Cache{
		entries:  make(map[string]cacheEntry),
		ticker:   time.NewTicker(interval),
		interval: interval,
	}

	go cache.reapLoop()

	return cache
}

func (c *Cache) Add(key string, value []byte, prev string, next string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key] = cacheEntry{createdAt: time.Now(), val: value, previous: prev, next: next}
}

func (c *Cache) Get(key string) ([]byte, bool, string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.entries[key]

	if !ok {
		return nil, ok, "", ""
	}

	return entry.val, ok, entry.previous, entry.next
}

func (c *Cache) reapLoop() {
	for range c.ticker.C {
		c.mu.Lock()

		for k, v := range c.entries {
			if time.Since(v.createdAt) > c.interval {
				delete(c.entries, k)
			}
		}

		c.mu.Unlock()
	}
}
