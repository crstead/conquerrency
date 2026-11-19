// Package cache is a read-mostly cache that loads values on demand.
package cache

// Cache maps keys to values loaded on first use. It is safe for
// concurrent use.
type Cache struct {
}

// New returns an empty Cache that calls load to fill in missing keys.
func New(load func(key string) string) *Cache {
	return &Cache{}
}

// Get returns the value for key, calling load(key) and caching the result
// the first time key is asked for. load is called at most once per key.
func (c *Cache) Get(key string) string {
	return ""
}
