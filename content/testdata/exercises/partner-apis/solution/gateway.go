// Package gateway sends requests to partner APIs, each behind its own
// circuit breaker.
package gateway

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned by Do, without calling f, when the upstream's
// breaker refuses the request.
var ErrOpen = errors.New("gateway: circuit open")

// Settings are one upstream's breaker settings, kept in the config service.
type Settings struct {
	Threshold int           // failures in a row that open the breaker
	CoolDown  time.Duration // how long it stays open before a trial
}

// Gateway sends requests to partner APIs ("upstreams"). Each upstream has
// its own breaker, created the first time the upstream is used.
type Gateway struct {
	load func(upstream string) Settings // asks the config service; slow

	mu      sync.Mutex
	entries map[string]*entry
}

// entry is an upstream's place in the gateway, claimed by the first
// request to it. b is set, and ready closed, once its settings are loaded.
type entry struct {
	ready chan struct{}
	b     *breaker
}

// New returns a Gateway that gets each upstream's breaker settings from
// load.
func New(load func(upstream string) Settings) *Gateway {
	return &Gateway{load: load, entries: map[string]*entry{}}
}

// Do sends a request to upstream by calling f, unless upstream's breaker
// refuses, and returns f's error or ErrOpen.
func (g *Gateway) Do(upstream string, f func() error) error {
	return g.breakerFor(upstream).call(f)
}

// State reports upstream's breaker state for the status page: "closed",
// "open" or "half-open". An upstream that hasn't been used is "closed".
func (g *Gateway) State(upstream string) string {
	g.mu.Lock()
	e := g.entries[upstream]
	g.mu.Unlock()
	if e == nil {
		return "closed"
	}
	select {
	case <-e.ready:
		return e.b.state()
	default:
		return "closed" // its settings are still loading
	}
}

// breakerFor returns upstream's breaker, creating it on first use.
func (g *Gateway) breakerFor(upstream string) *breaker {
	// Looking up and claiming the upstream happen in one critical section,
	// so exactly one request creates its breaker; every other request
	// shares it, and with it the count of failures.
	g.mu.Lock()
	e, ok := g.entries[upstream]
	if !ok {
		e = &entry{ready: make(chan struct{})}
		g.entries[upstream] = e
	}
	g.mu.Unlock()
	if ok {
		<-e.ready // wait for the settings, if they're still loading
		return e.b
	}
	// The settings are loaded without g.mu, so requests to the other
	// upstreams don't wait for the config service.
	e.b = &breaker{settings: g.load(upstream)}
	close(e.ready)
	return e.b
}

type state int

const (
	closed state = iota
	open
	halfOpen
)

// breaker is one upstream's circuit breaker.
type breaker struct {
	settings Settings

	mu       sync.Mutex
	st       state
	failures int
	openedAt time.Time
}

func (b *breaker) call(f func() error) error {
	b.mu.Lock()
	trial := false
	switch b.st {
	case open:
		if time.Since(b.openedAt) < b.settings.CoolDown {
			b.mu.Unlock()
			return ErrOpen
		}
		b.st, trial = halfOpen, true
	case halfOpen:
		b.mu.Unlock()
		return ErrOpen
	}
	b.mu.Unlock()

	err := f()

	b.mu.Lock()
	defer b.mu.Unlock()
	switch {
	case trial && err != nil:
		b.st, b.openedAt = open, time.Now()
	case trial:
		b.st, b.failures = closed, 0
	case b.st != closed:
		// Started while closed, but the breaker has moved on.
	case err != nil:
		b.failures++
		if b.failures >= b.settings.Threshold {
			b.st, b.openedAt = open, time.Now()
		}
	default:
		b.failures = 0
	}
	return err
}

func (b *breaker) state() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return [...]string{"closed", "open", "half-open"}[b.st]
}
