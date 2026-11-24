package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

// bucket keeps calls to the suggestions API within perSecond calls a
// second: a refill goroutine adds a token every 1/perSecond of a second,
// and each call takes one.
type bucket struct {
	tokens chan struct{}
	stop   chan struct{}
	done   chan struct{}
}

func newBucket(perSecond int) *bucket {
	b := &bucket{
		tokens: make(chan struct{}, perSecond),
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
	}
	go b.refill(time.Second / time.Duration(perSecond))
	return b
}

func (b *bucket) refill(every time.Duration) {
	defer close(b.done)
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-t.C:
			select {
			case b.tokens <- struct{}{}:
			default: // full: nobody needs it
			}
		case <-b.stop:
			return
		}
	}
}

// wait blocks until the call may go ahead, or ctx is done.
func (b *bucket) wait(ctx context.Context) error {
	select {
	case <-b.tokens:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *bucket) Close() {
	close(b.stop)
	<-b.done
}

// busiest returns the most calls made in any span of one second.
func busiest(calls []time.Duration) int {
	most := 0
	for i := range calls {
		n := 0
		for j := i; j < len(calls) && calls[j]-calls[i] < time.Second; j++ {
			n++
		}
		most = max(most, n)
	}
	return most
}

func run() []string {
	// The suggestions provider allows at most 10 calls in any second.
	b := newBucket(10)
	defer b.Close()

	time.Sleep(2550 * time.Millisecond) // the shop is quiet for a while

	// Then a newsletter goes out, and 30 shoppers start typing at once.
	start := time.Now()
	var mu sync.Mutex
	var calls []time.Duration
	var wg sync.WaitGroup
	for range 30 {
		wg.Go(func() {
			if b.wait(context.Background()) != nil {
				return
			}
			mu.Lock()
			calls = append(calls, time.Since(start)) // call the suggestions API
			mu.Unlock()
		})
	}
	wg.Wait()
	slices.Sort(calls)
	return []string{
		fmt.Sprintf("busiest second: %d calls", busiest(calls)),
		fmt.Sprintf("all 30 done after %v", calls[len(calls)-1].Round(10*time.Millisecond)),
	}
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
