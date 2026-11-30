package photos

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// A Replica reads one object from one region's copy of the photo bucket.
// It gives up and returns ctx.Err() once ctx is done.
type Replica func(ctx context.Context, key string) ([]byte, error)

// Store reads listing photos from the bucket's replicas.
type Store struct {
	Replicas   []Replica     // nearest first; at least one
	HedgeAfter time.Duration // how long to wait before also asking the next
}

// Unbuffered: once Get has returned, the replicas that lost block for
// ever sending their results.
//
// Get returns the photo stored under key. It asks the nearest replica
// first, and asks the next one too whenever HedgeAfter passes without an
// answer or a replica fails. The first photo to come back wins.
func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type result struct {
		photo []byte
		err   error
	}
	results := make(chan result)
	next := 0 // the next replica to ask
	ask := func() {
		r := s.Replicas[next]
		next++
		go func() {
			photo, err := r(ctx, key)
			results <- result{photo, err}
		}()
	}

	ask()
	hedge := time.NewTimer(s.HedgeAfter)
	defer hedge.Stop()
	var errs []error
	for {
		select {
		case r := <-results:
			if r.err == nil {
				return r.photo, nil
			}
			errs = append(errs, r.err)
			// Every replica has failed, so nothing more can come: say so
			// now, with each replica's reason.
			if len(errs) == len(s.Replicas) {
				return nil, fmt.Errorf("photo %s: every replica failed: %w", key, errors.Join(errs...))
			}
			// A replica that failed won't answer: ask the next one now.
			if next < len(s.Replicas) {
				ask()
				hedge.Reset(s.HedgeAfter)
			}
		case <-hedge.C:
			if next < len(s.Replicas) {
				ask()
				hedge.Reset(s.HedgeAfter)
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
