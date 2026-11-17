package prices

import "sync"

// A read lock for the lookup and a write lock for the store: still two
// separate critical sections with the fetch in the gap between them.
type Cache struct {
	fetch func(sku string) int

	mu     sync.RWMutex
	prices map[string]int
}

func New(fetch func(sku string) int) *Cache {
	return &Cache{fetch: fetch, prices: map[string]int{}}
}

func (c *Cache) Price(sku string) int {
	c.mu.RLock()
	p, ok := c.prices[sku]
	c.mu.RUnlock()
	if ok {
		return p
	}
	p = c.fetch(sku)
	c.mu.Lock()
	c.prices[sku] = p
	c.mu.Unlock()
	return p
}
