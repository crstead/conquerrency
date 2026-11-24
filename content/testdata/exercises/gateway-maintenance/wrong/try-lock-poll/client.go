// Package gateway calls a payment gateway that has maintenance windows.
package gateway

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Keeps the mutex for the window but polls it with TryLock, sleeping in
// between, so a waiting Do can see its ctx: calls now go through up to a
// poll interval late, and overlapping windows still queue up behind each
// other.
type Client struct {
	window sync.Mutex
	in     atomic.Bool
}

func (c *Client) Maintenance(d time.Duration) {
	go func() {
		c.window.Lock()
		c.in.Store(true)
		time.Sleep(d)
		c.in.Store(false)
		c.window.Unlock()
	}()
}

func (c *Client) InMaintenance() bool { return c.in.Load() }

func (c *Client) Do(ctx context.Context, call func(ctx context.Context) error) error {
	for !c.window.TryLock() {
		select {
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	c.window.Unlock()
	return call(ctx)
}
