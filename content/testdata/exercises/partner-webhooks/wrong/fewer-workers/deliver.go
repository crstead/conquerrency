package webhook

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// An Event is one webhook to deliver to the partner.
type Event struct {
	ID   string
	Body []byte
}

// A Poster sends one event to the partner's endpoint. It honours ctx.
type Poster func(ctx context.Context, e Event) error

const (
	workers    = 10          // deliveries in progress at once
	tries      = 3           // posts per event before giving up on it
	retryAfter = time.Second // the wait before posting a failed event again
)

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

// DeliverAll delivers every event to the partner with a pool of workers,
// keeping to the partner's limit of perSecond requests in any second. It
// returns an error wrapping the last failure of every event that couldn't
// be delivered, or one that is ctx.Err() once ctx is done.
func DeliverAll(ctx context.Context, events []Event, perSecond int, post Poster) error {
	lim := newLimiter(perSecond, time.Second)
	jobs := make(chan Event)
	go func() {
		defer close(jobs)
		for _, e := range events {
			select {
			case jobs <- e:
			case <-ctx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	var errs []error
	var wg sync.WaitGroup
	// No more workers than the limit, so the posts in flight can't go
	// over it. But a retry doesn't need a new token.
	for range min(workers, perSecond) {
		wg.Go(func() {
			for e := range jobs {
				if err := lim.wait(ctx); err != nil {
					continue
				}
				if err := deliver(ctx, e, post); err != nil && ctx.Err() == nil {
					mu.Lock()
					errs = append(errs, err)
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

// deliver posts one event, trying again after retryAfter if it fails, up to
// tries posts in all.
func deliver(ctx context.Context, e Event, post Poster) error {
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			select {
			case <-time.After(retryAfter):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err = post(ctx, e); err == nil {
			return nil
		}
	}
	return fmt.Errorf("event %s: %w", e.ID, err)
}
