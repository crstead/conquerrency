// Package cache is a read-mostly cache that loads values on demand.
package cache

import "sync"

// Cache maps keys to values loaded on first use. It is safe for
// concurrent use.
type Cache struct {
	load func(key string) string

	mu sync.RWMutex
	m  map[string]string
}

// New returns an empty Cache that calls load to fill in missing keys.
func New(load func(key string) string) *Cache {
	return &Cache{load: load, m: make(map[string]string)}
}

// Get returns the value for key, calling load(key) and caching the result
// the first time key is asked for. load is called at most once per key.
func (c *Cache) Get(key string) string {
	c.mu.RLock()
	v, ok := c.m[key]
	c.mu.RUnlock()
	if ok {
		return v
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.m[key]; ok {
		return v
	}
	v = c.load(key)
	c.m[key] = v
	return v
}
