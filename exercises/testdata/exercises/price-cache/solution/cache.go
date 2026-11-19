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
	// Locking the lookup and the store separately leaves a gap between
	// them: every caller that misses before the first store fetches too.
	// Holding the lock from the check to the store makes "miss, fetch,
	// store" one step, so later callers wait and then find the price.
	c.mu.Lock()
	defer c.mu.Unlock()
	if p, ok := c.prices[sku]; ok {
		return p
	}
	p := c.fetch(sku)
	c.prices[sku] = p
	return p
}
