package main

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

var (
	errDown = errors.New("hub: restarting")
	errBusy = errors.New("hub: too many handshakes, try later")
)

// hub is the payment hub that the shops' tills connect to. It can do 50
// handshakes at a time, each taking 20ms, and turns away a till that
// arrives while all 50 are in use.
type hub struct {
	start time.Time
	upAt  time.Duration // when the hub has finished restarting
	slots chan struct{}

	mu        sync.Mutex
	tried     map[time.Duration]int // attempts, by when they were made
	connected map[time.Duration]int // successful attempts, by when they were made
	last      time.Duration         // when the last handshake finished
}

func newHub(upAt time.Duration) *hub {
	return &hub{
		start:     time.Now(),
		upAt:      upAt,
		slots:     make(chan struct{}, 50),
		tried:     map[time.Duration]int{},
		connected: map[time.Duration]int{},
	}
}

func (h *hub) connect() error {
	at := time.Since(h.start).Round(10 * time.Millisecond)
	h.mu.Lock()
	h.tried[at]++
	h.mu.Unlock()
	if time.Since(h.start) < h.upAt {
		return errDown
	}
	select {
	case h.slots <- struct{}{}:
	default:
		return errBusy
	}
	time.Sleep(20 * time.Millisecond) // the handshake
	<-h.slots
	h.mu.Lock()
	h.connected[at]++
	h.last = max(h.last, time.Since(h.start))
	h.mu.Unlock()
	return nil
}

// reconnect connects one till to the hub, backing off between attempts:
// 100ms after the first failure, then 200ms, 400ms and so on.
func reconnect(h *hub) {
	delay := 100 * time.Millisecond
	for h.connect() != nil {
		time.Sleep(delay)
		delay *= 2
	}
}

func run() []string {
	// The hub restarts after an update and is back after 50ms. All 200
	// tills lost their connection at the same moment and reconnect.
	h := newHub(50 * time.Millisecond)
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { reconnect(h) })
	}
	wg.Wait()

	var out []string
	for _, at := range slices.Sorted(maps.Keys(h.tried)) {
		out = append(out, fmt.Sprintf("at %v: %d tried, %d connected", at, h.tried[at], h.connected[at]))
	}
	out = append(out, fmt.Sprintf("all connected after %v", h.last.Round(10*time.Millisecond)))
	return out
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
