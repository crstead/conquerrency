package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var ErrClosed = errors.New("mailer: shut down")

// Mailer sends a newsletter campaign's emails with a few workers.
type Mailer struct {
	queue chan string
	quit  chan struct{}
	wg    sync.WaitGroup

	mu     sync.Mutex
	closed bool
}

func NewMailer(workers, size int, send func(to string)) *Mailer {
	m := &Mailer{queue: make(chan string, size), quit: make(chan struct{})}
	for range workers {
		m.wg.Go(func() {
			for {
				select {
				case <-m.quit:
					return
				case to := <-m.queue:
					send(to)
				}
			}
		})
	}
	return m
}

// Enqueue queues an email for sending; ErrClosed after Shutdown.
func (m *Mailer) Enqueue(to string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return ErrClosed
	}
	m.queue <- to
	return nil
}

// Shutdown stops taking emails and waits for the workers to finish.
func (m *Mailer) Shutdown() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	close(m.quit)
	m.wg.Wait()
}

func main() {
	var sent atomic.Int32
	m := NewMailer(2, 10, func(to string) {
		time.Sleep(50 * time.Millisecond) // the mail provider's API
		sent.Add(1)
	})
	accepted := 0
	for i := range 10 {
		if m.Enqueue(fmt.Sprintf("subscriber-%d@example.com", i)) == nil {
			accepted++
		}
	}
	// The campaign has been handed over; the process is being redeployed.
	m.Shutdown()
	fmt.Printf("accepted %d, sent %d\n", accepted, sent.Load())
}
