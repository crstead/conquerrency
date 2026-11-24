package main

import (
	"fmt"
	"sync"
	"time"
)

// Alert is raised by the monitoring system.
type Alert struct {
	Service string
	Seq     int
}

// Hub passes every alert on to every channel that notifies the on-call
// engineers: push notifications, the status page, an email digest.
type Hub struct {
	mu   sync.Mutex
	subs []chan Alert
}

// Subscribe returns a channel that receives every alert published from now
// on. It has room for 4 alerts, to absorb bursts.
func (h *Hub) Subscribe() <-chan Alert {
	ch := make(chan Alert, 4)
	h.mu.Lock()
	h.subs = append(h.subs, ch)
	h.mu.Unlock()
	return ch
}

// Publish passes a on to every subscriber.
func (h *Hub) Publish(a Alert) {
	h.mu.Lock()
	subs := h.subs
	h.mu.Unlock()
	for _, ch := range subs {
		ch <- a
	}
}

// Close closes every subscriber's channel, once nothing more will be
// published.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, ch := range h.subs {
		close(ch)
	}
}

func run() {
	h := &Hub{}
	start := time.Now()
	var wg sync.WaitGroup

	// The email digest writes each alert to the mail server: 100ms each.
	email := h.Subscribe()
	wg.Go(func() {
		for range email {
			time.Sleep(100 * time.Millisecond)
		}
	})

	// Push notifications go straight to the engineers' phones.
	push := h.Subscribe()
	wg.Go(func() {
		n := 0
		for a := range push {
			n++
			if a.Seq == 20 {
				fmt.Printf("push: alert 20 reached the phones after %v\n", time.Since(start).Round(100*time.Millisecond))
			}
		}
		fmt.Println("push: alerts sent:", n)
	})

	// The database goes down: 20 alerts in a burst.
	for seq := 1; seq <= 20; seq++ {
		h.Publish(Alert{Service: "orders-db", Seq: seq})
	}
	h.Close()
	wg.Wait()
}

func main() {
	run()
}
