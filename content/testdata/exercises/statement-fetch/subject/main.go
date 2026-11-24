package main

import (
	"fmt"
	"slices"
	"sync"
	"time"
)

// bankLimit is the bank API's limit: at most 5 calls in any second. Over
// that, the bank revokes the app's API key.
const bankLimit = 5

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

func (l *limiter) wait() {
	<-l.tokens
	time.AfterFunc(l.per, func() { l.tokens <- struct{}{} })
}

// bank is a stand-in for the bank's API. A call takes 100ms, but while the
// bank is down for maintenance, calls hang until it's back up.
type bank struct {
	start time.Time
	upAt  time.Duration // when the maintenance ends, from start

	mu    sync.Mutex
	calls []time.Duration
}

func (b *bank) statement(customer int) {
	b.mu.Lock()
	b.calls = append(b.calls, time.Since(b.start))
	b.mu.Unlock()
	if wait := b.upAt - time.Since(b.start); wait > 0 {
		time.Sleep(wait)
	}
	time.Sleep(100 * time.Millisecond)
}

// fetchAll fetches every customer's statement. A scheduler goroutine
// queues the customers, keeping within the bank's limit, and four workers
// fetch the statements from the queue.
func fetchAll(customers []int, b *bank, queueSize int) {
	lim := newLimiter(bankLimit, time.Second)
	queue := make(chan int, queueSize)
	go func() {
		defer close(queue)
		for _, c := range customers {
			lim.wait()
			queue <- c
		}
	}()

	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for c := range queue {
				b.statement(c)
			}
		})
	}
	wg.Wait()
}

// busiest returns the most calls made in any span of one second.
func busiest(calls []time.Duration) int {
	calls = slices.Clone(calls)
	slices.Sort(calls)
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
	var customers []int
	for i := range 100 {
		customers = append(customers, 1000+i)
	}
	// The bank is down for maintenance for the first ten seconds.
	b := &bank{start: time.Now(), upAt: 10 * time.Second}
	fetchAll(customers, b, 50)
	return []string{
		fmt.Sprintf("busiest second: %d calls", busiest(b.calls)),
		fmt.Sprintf("all fetched after %v", time.Since(b.start).Round(100*time.Millisecond)),
	}
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
