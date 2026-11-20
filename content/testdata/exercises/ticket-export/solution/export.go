package export

import (
	"context"
	"sync"
)

// Ticket is one support ticket.
type Ticket struct {
	ID   int
	Body string
}

// Redact reads tickets one at a time with next, which reports false once
// there are no more, and redacts them with a pool of `workers` goroutines.
// Each redacted ticket is sent on the returned channel as soon as it's
// ready. The channel is closed once every ticket has been sent, or soon
// after ctx is done. workers is at least 1.
func Redact(ctx context.Context, next func() (Ticket, bool), workers int, redact func(Ticket) Ticket) <-chan Ticket {
	jobs := make(chan Ticket)
	go func() {
		// Close on every way out, not only when the tickets run out: a
		// worker waiting in its range over jobs finds out about
		// cancellation only through this close.
		defer close(jobs)
		for {
			if ctx.Err() != nil {
				return
			}
			t, ok := next()
			if !ok {
				return
			}
			select {
			case jobs <- t:
			case <-ctx.Done():
				return
			}
		}
	}()

	out := make(chan Ticket)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for t := range jobs {
				select {
				case out <- redact(t):
				case <-ctx.Done():
					return
				}
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
