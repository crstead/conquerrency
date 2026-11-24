package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Reading is a telemetry reading from a warehouse robot.
type Reading struct {
	Robot   string
	Battery int // percent
}

// Telemetry passes every reading on to the dashboard panels that are open.
type Telemetry struct {
	mu   sync.Mutex
	subs map[chan Reading]struct{}
}

func NewTelemetry() *Telemetry {
	return &Telemetry{subs: map[chan Reading]struct{}{}}
}

// Subscribe returns a channel of readings and a function that stops them.
func (t *Telemetry) Subscribe() (<-chan Reading, func()) {
	ch := make(chan Reading, 16)
	t.mu.Lock()
	t.subs[ch] = struct{}{}
	t.mu.Unlock()
	return ch, func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		// Don't close ch: Publish might be sending to it.
		delete(t.subs, ch)
	}
}

// Publish passes r on to every subscriber; one that's behind misses it.
func (t *Telemetry) Publish(r Reading) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for ch := range t.subs {
		select {
		case ch <- r:
		default:
		}
	}
}

// Panel is a dashboard panel showing robots' battery levels.
type Panel struct {
	stop func()
	mu   sync.Mutex
	last map[string]int
}

func OpenPanel(t *Telemetry) *Panel {
	ch, stop := t.Subscribe()
	p := &Panel{stop: stop, last: map[string]int{}}
	go func() {
		for r := range ch {
			p.mu.Lock()
			p.last[r.Robot] = r.Battery
			p.mu.Unlock()
		}
	}()
	return p
}

// Close is called when the operator closes the panel.
func (p *Panel) Close() { p.stop() }

func run() {
	t := NewTelemetry()
	var panels []*Panel
	for range 3 {
		panels = append(panels, OpenPanel(t))
	}
	for i := range 10 {
		t.Publish(Reading{Robot: fmt.Sprintf("picker-%d", i%4), Battery: 90 - i})
	}
	for _, p := range panels {
		p.Close()
	}
	time.Sleep(100 * time.Millisecond)
	fmt.Println("panels closed, goroutines:", runtime.NumGoroutine())
}

func main() {
	run()
}
