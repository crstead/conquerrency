// Package rates finds the cheapest shipping rate across carriers.
package rates

import (
	"errors"
	"sync"
	"time"
)

// ErrNoQuote is returned by Cheapest when no carrier gave a quote.
var ErrNoQuote = errors.New("rates: no carrier gave a quote")

// errOpen means a carrier's breaker refused the request.
var errOpen = errors.New("rates: breaker open")

const (
	threshold = 3                // failed quotes in a row that open a breaker
	coolDown  = 30 * time.Second // how long an open breaker leaves its carrier alone
)

// Parcel is what's being shipped.
type Parcel struct {
	Grams    int
	Postcode string
}

// Carrier is one shipping carrier's rate API.
type Carrier struct {
	Name  string
	Quote func(Parcel) (cents int, err error)
}

type state int

const (
	closed   state = iota
	open           // refusing until the cool-down has passed
	halfOpen       // one trial in flight; refusing everything else
)

// guarded is a carrier behind its own circuit breaker.
type guarded struct {
	Carrier

	mu       sync.Mutex
	state    state
	failures int       // failed quotes in a row
	openedAt time.Time // when the breaker last opened
}

// quote asks the carrier for a quote, unless its breaker refuses.
func (g *guarded) quote(p Parcel) (int, error) {
	// Decide, and claim the trial if one is due, in one critical section:
	// the first caller to see the cool-down over moves the breaker to
	// half-open, so every caller after it is refused.
	g.mu.Lock()
	trial := false
	switch g.state {
	case open:
		if time.Since(g.openedAt) < coolDown {
			g.mu.Unlock()
			return 0, errOpen
		}
		g.state = halfOpen
		trial = true
	case halfOpen:
		g.mu.Unlock()
		return 0, errOpen
	}
	g.mu.Unlock()

	// The carrier is asked without the lock, so quotes run at once.
	cents, err := g.Quote(p)

	g.mu.Lock()
	defer g.mu.Unlock()
	switch {
	case trial && err != nil:
		g.state, g.openedAt = open, time.Now()
	case trial:
		g.state, g.failures = closed, 0
	case g.state != closed:
		// Started while closed, but the breaker has moved on since.
	case err != nil:
		g.failures++
		if g.failures >= threshold {
			g.state, g.openedAt = open, time.Now()
		}
	default:
		g.failures = 0
	}
	return cents, err
}

// Shopper finds the cheapest rate for a parcel.
type Shopper struct {
	carriers []*guarded
}

func NewShopper(carriers ...Carrier) *Shopper {
	s := &Shopper{}
	for _, c := range carriers {
		s.carriers = append(s.carriers, &guarded{Carrier: c})
	}
	return s
}

// Cheapest asks every carrier whose breaker lets the request through, all
// at once, and returns the name and quote of the cheapest.
func (s *Shopper) Cheapest(p Parcel) (carrier string, cents int, err error) {
	type answer struct {
		carrier string
		cents   int
	}
	var (
		mu      sync.Mutex
		answers []answer
		wg      sync.WaitGroup
	)
	for _, g := range s.carriers {
		wg.Go(func() {
			c, err := g.quote(p)
			if err != nil {
				return
			}
			mu.Lock()
			answers = append(answers, answer{g.Name, c})
			mu.Unlock()
		})
	}
	wg.Wait()
	if len(answers) == 0 {
		return "", 0, ErrNoQuote
	}
	best := answers[0]
	for _, a := range answers[1:] {
		if a.cents < best.cents || a.cents == best.cents && a.carrier < best.carrier {
			best = a
		}
	}
	return best.carrier, best.cents, nil
}
