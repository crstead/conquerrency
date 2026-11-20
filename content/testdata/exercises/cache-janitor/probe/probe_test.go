package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// Expired entries are swept while the cache is open.
func TestCloseLeavesJanitorBlocked(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache(50*time.Millisecond, 10*time.Millisecond)
		c.Set("k", "v")
		time.Sleep(200 * time.Millisecond)
		if n := c.Len(); n != 0 {
			t.Errorf("Len after 200ms = %d, want 0", n)
		}
		c.Close()
		// The ticker is stopped, but the janitor is still ranging over its
		// channel, which is never closed: synctest fails with "blocked
		// goroutines remain".
	})
}
