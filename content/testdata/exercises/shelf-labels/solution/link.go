package labels

import (
	"context"
	"time"
)

// A Conn is a live connection to the pricing server. Serve pushes price
// changes to the shelf labels until the connection drops, and returns why.
// It returns ctx.Err() once ctx is done.
type Conn interface {
	Serve(ctx context.Context) error
}

// A Dialer connects to the pricing server. It honours ctx.
type Dialer func(ctx context.Context) (Conn, error)

const (
	base     = time.Second // the wait after the first failed dial
	maxDelay = time.Minute // the longest wait between dials
)

// Keep keeps the store's label gateway connected to the pricing server
// until ctx is done, then returns ctx.Err(). A dropped connection is dialled
// again at once; a failed dial is tried again after a wait that doubles
// each time, from base up to maxDelay.
func Keep(ctx context.Context, dial Dialer) error {
	delay := base
	for {
		conn, err := dial(ctx)
		if err == nil {
			// Connected: the outage is over, so the next one starts its
			// backoff from base again.
			delay = base
			conn.Serve(ctx)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue // dropped: dial again at once
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return ctx.Err()
		}
		delay = min(delay*2, maxDelay)
	}
}
