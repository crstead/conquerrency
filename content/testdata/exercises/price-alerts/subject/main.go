package main

import (
	"fmt"
	"sync"
	"time"
)

type Quote struct {
	Symbol string
	Price  int
}

// Feed fans stock quotes out to subscribers.
type Feed struct {
	mu   sync.Mutex
	subs map[int]chan Quote
	next int
}

func NewFeed() *Feed { return &Feed{subs: map[int]chan Quote{}} }

// Subscribe returns a subscription id and a channel that receives every
// quote published from now on.
func (f *Feed) Subscribe() (int, <-chan Quote) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	ch := make(chan Quote)
	f.subs[f.next] = ch
	return f.next, ch
}

// Unsubscribe ends a subscription and closes its channel.
func (f *Feed) Unsubscribe(id int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	close(f.subs[id])
	delete(f.subs, id)
}

// Publish delivers a quote to every subscriber.
func (f *Feed) Publish(q Quote) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, ch := range f.subs {
		ch <- q
	}
}

// notify sends a push notification to the user's phone; it takes a moment.
func notify(msg string) {
	time.Sleep(10 * time.Millisecond)
	fmt.Println("notified:", msg)
}

// alert fires once, the first time sym trades at or above limit, and then
// unsubscribes.
func alert(f *Feed, sym string, limit int) {
	id, quotes := f.Subscribe()
	for q := range quotes {
		if q.Symbol == sym && q.Price >= limit {
			notify(fmt.Sprintf("%s is at %d", sym, q.Price))
			f.Unsubscribe(id)
		}
	}
}

func run() {
	f := NewFeed()
	done := make(chan struct{})
	go func() {
		alert(f, "ACME", 100)
		close(done)
	}()
	time.Sleep(10 * time.Millisecond) // let the alert subscribe

	for _, p := range []int{98, 99, 101, 102, 103} {
		f.Publish(Quote{"ACME", p})
		fmt.Println("published", p)
	}
	<-done
}

func main() {
	run()
}
