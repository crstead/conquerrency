package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Breaker keeps the shop's product pages from waiting on the
// recommendations model server while it's down. Its state is owned by one
// goroutine, loop; callers talk to it over channels, so there's no mutex.
type Breaker struct {
	threshold int
	coolDown  time.Duration

	allow  chan chan bool // ask whether a call may go ahead
	report chan error     // tell the breaker how a call went
	quit   chan struct{}  // closed by Close
}

func NewBreaker(threshold int, coolDown time.Duration) *Breaker {
	b := &Breaker{
		threshold: threshold,
		coolDown:  coolDown,
		allow:     make(chan chan bool),
		report:    make(chan error),
		quit:      make(chan struct{}),
	}
	go b.loop()
	return b
}

func (b *Breaker) loop() {
	var (
		open     bool
		failures int
		openedAt time.Time
	)
	for {
		select {
		case reply := <-b.allow:
			// Closed, or open with the cool-down over: let the call
			// through (in the second case, as the trial).
			reply <- !open || time.Since(openedAt) >= b.coolDown
		case err := <-b.report:
			switch {
			case err == nil:
				open, failures = false, 0
			case open:
				openedAt = time.Now() // the trial failed: start over
			default:
				failures++
				if failures >= b.threshold {
					open, openedAt = true, time.Now()
				}
			}
		case <-b.quit:
			return
		}
	}
}

// Close stops the breaker once no more calls will be made.
func (b *Breaker) Close() { close(b.quit) }

var ErrOpen = errors.New("breaker: open")

// Call runs f unless the breaker refuses.
func (b *Breaker) Call(f func() error) error {
	reply := make(chan bool)
	b.allow <- reply
	if !<-reply {
		return ErrOpen
	}
	err := f()
	b.report <- err
	return err
}

// model is the recommendations model server.
type model struct {
	down  atomic.Bool
	calls atomic.Int32
}

func (m *model) recommend(product string) error {
	m.calls.Add(1)
	if m.down.Load() {
		return errors.New("connection refused")
	}
	time.Sleep(100 * time.Millisecond) // just restarted: slow until warmed up
	return nil
}

func run() {
	m := &model{}
	m.down.Store(true)
	b := NewBreaker(3, 50*time.Millisecond)
	defer b.Close()

	for range 3 {
		b.Call(func() error { return m.recommend("espresso-machine") })
	}

	// The model server restarts. After the cool-down, a burst of product
	// page views comes in.
	time.Sleep(60 * time.Millisecond)
	m.down.Store(false)
	m.calls.Store(0)
	var wg sync.WaitGroup
	for _, p := range []string{"grinder", "kettle", "milk-jug", "tamper", "scales", "beans", "filters", "mugs"} {
		wg.Go(func() {
			b.Call(func() error { return m.recommend(p) })
		})
	}
	wg.Wait()
	fmt.Println("calls to the model while it warmed up:", m.calls.Load())
}

func main() {
	run()
}
