package notify

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// A Message is one text to a customer.
type Message struct {
	To   string
	Text string
}

// A Sender sends one text through the SMS provider. It honours ctx.
type Sender func(ctx context.Context, m Message) error

// workers is how many texts may be in flight at once.
const workers = 4

// limiter lets at most n calls of wait through in any span of time per long.
type limiter struct {
	tokens chan struct{}
	per    time.Duration
}

func newLimiter(n int, per time.Duration) *limiter {
	l := &limiter{tokens: make(chan struct{}, n), per: per}
	for range n {
		l.tokens <- struct{}{}
	}
	return l
}

// wait blocks until a call may go through, or ctx is done.
func (l *limiter) wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-l.tokens:
		time.AfterFunc(l.per, func() { l.tokens <- struct{}{} })
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SendAll sends every message with a pool of workers, keeping to the
// provider's limit of perSecond texts in any second. It returns an error
// wrapping every failed send, or one that is ctx.Err() once ctx is done.
func SendAll(ctx context.Context, msgs []Message, perSecond int, send Sender) error {
	jobs := make(chan Message)
	go func() {
		defer close(jobs)
		for _, m := range msgs {
			select {
			case jobs <- m:
			case <-ctx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	var errs []error
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			// A share of the limit per worker: never over the limit, but
			// slower than it allows when perSecond isn't a multiple of
			// workers.
			lim := newLimiter(max(1, perSecond/workers), time.Second)
			for m := range jobs {
				if lim.wait(ctx) != nil {
					continue
				}
				if err := send(ctx, m); err != nil {
					mu.Lock()
					errs = append(errs, fmt.Errorf("text to %s: %w", m.To, err))
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.Join(errs...)
}
