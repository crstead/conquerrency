package export

import (
	"context"
	"sync"
)

type Ticket struct {
	ID   int
	Body string
}

// Each worker checks ctx before redacting, but a worker waiting in its
// range over jobs never gets that far: jobs is still never closed when the
// feeder gives up, so idle workers wait forever.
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
				if ctx.Err() != nil {
					return
				}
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
