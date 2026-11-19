package prices

import "sync"

// Checks again before storing, so the first price wins, but every caller
// that missed has already called fetch by then.
type Cache struct {
	fetch func(sku string) int

	mu     sync.Mutex
	prices map[string]int
}

func New(fetch func(sku string) int) *Cache {
	return &Cache{fetch: fetch, prices: map[string]int{}}
}

func (c *Cache) Price(sku string) int {
	c.mu.Lock()
	p, ok := c.prices[sku]
	c.mu.Unlock()
	if ok {
		return p
	}
	p = c.fetch(sku)
	c.mu.Lock()
	defer c.mu.Unlock()
	if existing, ok := c.prices[sku]; ok {
		return existing
	}
	c.prices[sku] = p
	return p
}
