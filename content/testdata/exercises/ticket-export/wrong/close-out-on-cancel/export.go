package export

import (
	"context"
	"sync"
)

type Ticket struct {
	ID   int
	Body string
}

// Closes out as soon as ctx is done, so the caller's range ends on time,
// but the idle workers are still stuck in their range over jobs, and the
// goroutine waiting for them with them; a worker that still sends after the
// close panics.
func Redact(ctx context.Context, next func() (Ticket, bool), workers int, redact func(Ticket) Ticket) <-chan Ticket {
	jobs := make(chan Ticket)
	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
			t, ok := next()
			if !ok {
				close(jobs)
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
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	go func() {
		select {
		case <-done:
		case <-ctx.Done():
		}
		close(out)
	}()
	return out
}
