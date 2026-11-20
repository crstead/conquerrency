package main

import (
	"errors"
	"fmt"
	"sync"
)

var ErrStopped = errors.New("quota: stopped")

type request struct {
	client string
	reply  chan bool
}

// A Quota lets each API client make up to limit calls. One goroutine,
// serve, owns the counts.
type Quota struct {
	limit int
	reqs  chan request
	quit  chan struct{} // closed by Stop
	done  chan struct{} // closed when serve has returned
}

func NewQuota(limit int) *Quota {
	q := &Quota{
		limit: limit,
		// Buffered, so that callers don't have to wait for serve to be
		// ready.
		reqs: make(chan request, 16),
		quit: make(chan struct{}),
		done: make(chan struct{}),
	}
	go q.serve()
	return q
}

func (q *Quota) serve() {
	defer close(q.done)
	used := map[string]int{}
	for {
		select {
		case r := <-q.reqs:
			if used[r.client] == q.limit {
				r.reply <- false
				continue
			}
			used[r.client]++
			r.reply <- true
		case <-q.quit:
			return
		}
	}
}

// Allow reports whether the client may make another call. Once the quota
// has been stopped, it returns ErrStopped.
func (q *Quota) Allow(client string) (bool, error) {
	r := request{client: client, reply: make(chan bool, 1)}
	select {
	case q.reqs <- r:
	case <-q.quit:
		return false, ErrStopped
	}
	return <-r.reply, nil
}

// Stop stops the quota and waits for serve to return.
func (q *Quota) Stop() {
	close(q.quit)
	<-q.done
}

func run() (allowed int) {
	q := NewQuota(10)

	// 32 API clients keep calling until the quota is stopped.
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := range 32 {
		wg.Go(func() {
			for {
				ok, err := q.Allow(fmt.Sprintf("client-%d", i))
				if err != nil {
					return
				}
				if ok {
					mu.Lock()
					allowed++
					mu.Unlock()
				}
			}
		})
	}

	// The admin client makes 100 calls, then shuts the service down.
	for range 100 {
		q.Allow("admin")
	}
	q.Stop()
	wg.Wait()
	return allowed
}

func main() {
	fmt.Println(run(), "calls allowed")
}
