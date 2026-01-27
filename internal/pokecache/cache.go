package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	entries  map[string]cacheEntry
	mu       *sync.Mutex
	ticker   *time.Ticker
	interval time.Duration
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{ticker: time.NewTicker(interval), interval: interval}

	go cache.reapLoop()

	return cache
}

func (c Cache) reapLoop() {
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
