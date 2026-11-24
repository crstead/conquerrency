package telemetry

import (
	"context"
	"math/rand/v2"
	"time"
)

// A Batch is a few minutes of a van's position and engine readings.
type Batch struct {
	Van  string
	Seq  int
	Data []byte
}

// A Sender uploads one batch to head office. It honours ctx.
type Sender func(ctx context.Context, b Batch) error

const (
	base     = time.Second     // d before a batch's first retry
	maxDelay = 5 * time.Minute // the most d can be
)

// Run uploads the batches in order as they arrive, retrying each until
// head office accepts it. It returns nil once batches is closed and all are
// uploaded, or ctx.Err() once ctx is done.
func Run(ctx context.Context, batches <-chan Batch, send Sender) error {
	for {
		select {
		case b, ok := <-batches:
			if !ok {
				return nil
			}
			if err := upload(ctx, b, send); err != nil {
				return err
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// upload sends b until it's accepted, or ctx is done.
func upload(ctx context.Context, b Batch, send Sender) error {
	d := base
	for {
		if err := send(ctx, b); err == nil {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-time.After(jitter(d)):
		case <-ctx.Done():
			return ctx.Err()
		}
		// Double d only up to the cap. Working it out as base<<(retry-1)
		// overflows time.Duration after a couple of hours of retries, and
		// the waits go negative or zero.
		d = min(d*2, maxDelay)
	}
}

// jitter returns a random wait between half and all of d.
func jitter(d time.Duration) time.Duration {
	return time.Duration(float64(d) * (0.5 + rand.Float64()/2))
}
