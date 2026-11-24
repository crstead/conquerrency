package main

import (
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

func (s state) String() string { return [...]string{"closed", "open", "half-open"}[s] }

// Breaker protects the SMS provider: after threshold failed sends in a
// row it opens, and sends are refused until coolDown has passed. Then one
// send goes through as a trial.
type Breaker struct {
	threshold int
	coolDown  time.Duration

	mu       sync.Mutex
	state    state
	failures int
	openedAt time.Time
}

func (b *Breaker) Call(send func() error) error {
	b.mu.Lock()
	switch b.state {
	case open:
		if time.Since(b.openedAt) < b.coolDown {
			b.mu.Unlock()
			return ErrOpen
		}
		b.state = halfOpen // this call is the trial
	case halfOpen:
		b.mu.Unlock()
		return ErrOpen
	}
	b.mu.Unlock()

	err := send()

	b.mu.Lock()
	defer b.mu.Unlock()
	if err != nil {
		b.failures++
		if b.state == halfOpen || b.failures >= b.threshold {
			b.state, b.openedAt = open, time.Now()
		}
		return err
	}
	b.state, b.failures = closed, 0
	return nil
}

func (b *Breaker) State() state {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

// provider is the SMS provider's API. It goes down while the first
// message, a long one split into several parts, is still being sent.
type provider struct {
	mu   sync.Mutex
	down bool
}

func (p *provider) send(to, text string) error {
	if len(text) > 160 {
		time.Sleep(100 * time.Millisecond) // a multi-part message: slow
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.down {
		return errors.New("503 service unavailable")
	}
	return nil
}

func run() {
	p := &provider{}
	b := &Breaker{threshold: 3, coolDown: time.Minute}

	// A dental clinic sends tomorrow's appointment reminders.
	var wg sync.WaitGroup
	wg.Go(func() {
		long := "Reminder: your appointment at Leith Dental is tomorrow at 9:40. " +
			"Please arrive 10 minutes early and bring a list of any medication you take. " +
			"Reply C to confirm or R to rebook."
		b.Call(func() error { return p.send("+447700900001", long) })
	})

	time.Sleep(10 * time.Millisecond)
	p.mu.Lock()
	p.down = true
	p.mu.Unlock()
	for i := range 3 {
		b.Call(func() error { return p.send(fmt.Sprintf("+44770090010%d", i), "Your appointment is tomorrow.") })
	}
	fmt.Println("after 3 failures:", b.State())

	wg.Wait()
	fmt.Println("after the long reminder was sent:", b.State())
}

func main() {
	run()
}
