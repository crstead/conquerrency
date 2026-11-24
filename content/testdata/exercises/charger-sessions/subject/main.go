package main

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

var (
	errDown = errors.New("backend: deploying")
	errBusy = errors.New("backend: 503, too many requests")
)

// backend is the charging network's backend. It can take 40 reports at a
// time, each taking 20ms, and turns away a report that arrives while all
// 40 are in use.
type backend struct {
	start time.Time
	upAt  time.Duration // when the new version is up
	slots chan struct{}

	mu       sync.Mutex
	tried    map[time.Duration]int // attempts, by when they were made
	accepted map[time.Duration]int // accepted attempts, by when they were made
	last     time.Duration         // when the last report was accepted
}

func newBackend(upAt time.Duration) *backend {
	return &backend{
		start:    time.Now(),
		upAt:     upAt,
		slots:    make(chan struct{}, 40),
		tried:    map[time.Duration]int{},
		accepted: map[time.Duration]int{},
	}
}

func (b *backend) report() error {
	at := time.Since(b.start).Round(time.Millisecond)
	b.mu.Lock()
	b.tried[at]++
	b.mu.Unlock()
	if time.Since(b.start) < b.upAt {
		return errDown
	}
	select {
	case b.slots <- struct{}{}:
	default:
		return errBusy
	}
	time.Sleep(20 * time.Millisecond) // storing the session
	<-b.slots
	b.mu.Lock()
	b.accepted[at]++
	b.last = max(b.last, time.Since(b.start))
	b.mu.Unlock()
	return nil
}

// firmware is the build of the chargers' firmware.
const firmware = 412

// charger reports a finished charging session to the backend, retrying
// with backoff and full jitter: a random wait of up to 100ms after the
// first failure, then up to 200ms, 400ms and so on. Each charger has its
// own generator, seeded so that a charger's log can be replayed in tests.
func charger(b *backend) {
	rng := rand.New(rand.NewPCG(1, firmware))
	delay := 100 * time.Millisecond
	for b.report() != nil {
		time.Sleep(time.Duration(rng.Int64N(int64(delay))))
		delay *= 2
	}
}

func run() []string {
	// The backend is redeployed and is back after 50ms. All 300 chargers
	// in the city finished a session while it was down.
	b := newBackend(50 * time.Millisecond)
	var wg sync.WaitGroup
	for range 300 {
		wg.Go(func() { charger(b) })
	}
	wg.Wait()

	var out []string
	for _, at := range slices.Sorted(maps.Keys(b.tried)) {
		out = append(out, fmt.Sprintf("at %v: %d tried, %d accepted", at, b.tried[at], b.accepted[at]))
	}
	out = append(out, fmt.Sprintf("all accepted after %v", b.last.Round(time.Millisecond)))
	return out
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
