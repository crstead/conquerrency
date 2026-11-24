package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrOpen = errors.New("breaker: open")

type state int

const (
	closed state = iota
	open
	halfOpen
)

// Breaker protects the tax service. Bookings call it with a deadline; the
// tax service's SDK takes no context, so Call enforces the deadline.
type Breaker struct {
	threshold int
	coolDown  time.Duration

	mu       sync.Mutex
	state    state
	failures int
	openedAt time.Time
}

func (b *Breaker) Call(ctx context.Context, f func() error) error {
	b.mu.Lock()
	trial := false
	switch b.state {
	case open:
		if time.Since(b.openedAt) < b.coolDown {
			b.mu.Unlock()
			return ErrOpen
		}
		b.state, trial = halfOpen, true
	case halfOpen:
		b.mu.Unlock()
		return ErrOpen
	}
	b.mu.Unlock()

	done := make(chan error, 1) // buffered, so f's goroutine can always finish
	go func() { done <- f() }()
	select {
	case err := <-done:
		b.record(trial, err)
		return err
	case <-ctx.Done():
		return ctx.Err() // the booking has given up: the result no longer matters
	}
}

func (b *Breaker) record(trial bool, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case trial && err != nil:
		b.state, b.openedAt = open, time.Now()
	case trial:
		b.state, b.failures = closed, 0
	case b.state != closed:
		// Started while closed, but the breaker has moved on.
	case err != nil:
		b.failures++
		if b.failures >= b.threshold {
			b.state, b.openedAt = open, time.Now()
		}
	default:
		b.failures = 0
	}
}

// taxService is the tax calculation service. After an outage, its first
// request is slow while it reloads its rate tables.
type taxService struct {
	mu   sync.Mutex
	down bool
	cold bool
}

func (s *taxService) compute(city string, cents int) error {
	s.mu.Lock()
	down, cold := s.down, s.cold
	s.cold = false
	s.mu.Unlock()
	if down {
		return errors.New("503 service unavailable")
	}
	if cold {
		time.Sleep(300 * time.Millisecond)
	}
	return nil
}

func run() {
	svc := &taxService{down: true}
	b := &Breaker{threshold: 2, coolDown: 100 * time.Millisecond}
	book := func(city string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		return b.Call(ctx, func() error { return svc.compute(city, 18900) })
	}

	book("Lisbon")
	book("Porto")

	// The tax service comes back up, cold.
	svc.mu.Lock()
	svc.down, svc.cold = false, true
	svc.mu.Unlock()
	time.Sleep(150 * time.Millisecond)
	fmt.Println("trial:", book("Faro"))

	time.Sleep(500 * time.Millisecond)
	taxed, refused := 0, 0
	for _, city := range []string{"Braga", "Coimbra", "Évora", "Sintra", "Cascais"} {
		if err := book(city); errors.Is(err, ErrOpen) {
			refused++
		} else if err == nil {
			taxed++
		}
	}
	fmt.Printf("bookings after the tax service recovered: %d taxed, %d refused\n", taxed, refused)
}

func main() {
	run()
}
