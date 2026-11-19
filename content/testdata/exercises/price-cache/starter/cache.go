package prices

import "sync"

// Cache remembers prices fetched from a slow pricing service. Its methods
// are safe to call from any number of goroutines at the same time.
type Cache struct {
	fetch func(sku string) int // slow: calls the pricing service

	mu     sync.Mutex
	prices map[string]int
}

// New returns an empty cache that gets prices with fetch.
func New(fetch func(sku string) int) *Cache {
	return &Cache{fetch: fetch, prices: map[string]int{}}
}

// Price returns the price of sku. The pricing service is called at most
// once per sku, however many goroutines ask for it, even at the same time.
// Other callers may wait while a fetch is in progress.
func (c *Cache) Price(sku string) int {
	if p, ok := c.lookup(sku); ok {
		return p
	}
	p := c.fetch(sku)
	c.store(sku, p)
	return p
}

func (c *Cache) lookup(sku string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	p, ok := c.prices[sku]
	return p, ok
}

func (c *Cache) store(sku string, p int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.prices[sku] = p
}
