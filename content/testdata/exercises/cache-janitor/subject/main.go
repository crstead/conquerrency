package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Cache holds session values that expire ttl after they are set. A janitor
// goroutine sweeps out expired entries every sweep interval.
type Cache struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]entry
	ticker  *time.Ticker
}

type entry struct {
	value   string
	expires time.Time
}

func NewCache(ttl, sweep time.Duration) *Cache {
	c := &Cache{
		ttl:     ttl,
		entries: map[string]entry{},
		ticker:  time.NewTicker(sweep),
	}
	go c.janitor()
	return c
}

func (c *Cache) janitor() {
	for now := range c.ticker.C {
		c.mu.Lock()
		for k, e := range c.entries {
			if now.After(e.expires) {
				delete(c.entries, k)
			}
		}
		c.mu.Unlock()
	}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = entry{value, time.Now().Add(c.ttl)}
}

func (c *Cache) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

// Close stops the janitor. The cache must not be used afterwards.
func (c *Cache) Close() {
	c.ticker.Stop()
}

func run() {
	c := NewCache(50*time.Millisecond, 10*time.Millisecond)
	c.Set("session:42", "alice")
	fmt.Println("before sweep:", c.Len())
	time.Sleep(200 * time.Millisecond)
	fmt.Println("after sweep:", c.Len())
	c.Close()

	// The admin API builds a short-lived cache for each report it renders.
	for range 100 {
		r := NewCache(time.Minute, time.Second)
		r.Set("report", "q3")
		r.Close()
	}
	time.Sleep(50 * time.Millisecond)
	fmt.Println("goroutines:", runtime.NumGoroutine())
}

func main() {
	run()
}
