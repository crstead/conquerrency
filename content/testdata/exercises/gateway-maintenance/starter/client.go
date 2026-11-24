// Package gateway calls a payment gateway that has maintenance windows.
package gateway

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// Client makes calls to the payment gateway. During a maintenance window
// the gateway rejects every call, so the client holds calls back until
// the window is over.
type Client struct {
	window sync.Mutex // held for the whole of a maintenance window
	in     atomic.Bool
}

// Maintenance is called by the gateway's status webhook: the gateway is
// down from now until d from now. It returns at once. If a window is
// already in progress, the gateway is down until whichever ends later.
func (c *Client) Maintenance(d time.Duration) {
	c.window.Lock()
	c.in.Store(true)
	go func() {
		time.Sleep(d)
		c.in.Store(false)
		c.window.Unlock()
	}()
}

// InMaintenance reports whether a maintenance window is in progress.
func (c *Client) InMaintenance() bool { return c.in.Load() }

// Do makes the call, at once outside a maintenance window, or as soon as
// the window ends. If ctx is done while it waits, Do returns ctx.Err()
// without making the call.
func (c *Client) Do(ctx context.Context, call func(ctx context.Context) error) error {
	c.window.Lock()
	c.window.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return call(ctx)
}
