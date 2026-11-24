// Package gateway calls a payment gateway that has maintenance windows.
package gateway

import (
	"context"
	"sync"
	"time"
)

// Client makes calls to the payment gateway. During a maintenance window
// the gateway rejects every call, so the client holds calls back until
// the window is over.
type Client struct {
	// The mutex only guards until, and is never held while waiting.
	// Waiting is done on timers and channels, which callers can give up
	// on and which a synctest bubble sees as durably blocked.
	mu    sync.Mutex
	until time.Time // end of the maintenance window; zero if none
}

// Maintenance is called by the gateway's status webhook: the gateway is
// down from now until d from now. It returns at once. If a window is
// already in progress, the gateway is down until whichever ends later.
func (c *Client) Maintenance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if end := time.Now().Add(d); end.After(c.until) {
		c.until = end
	}
}

// InMaintenance reports whether a maintenance window is in progress.
func (c *Client) InMaintenance() bool {
	return c.wait() > 0
}

// wait is how long until the window ends: 0 outside a window.
func (c *Client) wait() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return max(time.Until(c.until), 0)
}

// Do makes the call, at once outside a maintenance window, or as soon as
// the window ends. If ctx is done while it waits, Do returns ctx.Err()
// without making the call.
func (c *Client) Do(ctx context.Context, call func(ctx context.Context) error) error {
	// Loop: the window may have been extended while we waited.
	for d := c.wait(); d > 0; d = c.wait() {
		t := time.NewTimer(d)
		select {
		case <-t.C:
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return call(ctx)
}
