// Package fraud scores card payments with the fraud-scoring service.
package fraud

import (
	"errors"
	"sync"
	"time"
)

// ErrOpen is returned by Score, without calling the service, while the
// breaker is open. The payment then goes through the fallback rules.
var ErrOpen = errors.New("fraud: breaker open")

const (
	threshold = 5           // failed scores in a row that open the breaker
	coolDown  = time.Minute // how long the breaker stays open before a trial
)

// Payment is a card payment to score.
type Payment struct {
	ID          string
	AmountCents int
	Country     string
}

type state int

const (
	closed     state = iota
	open             // refusing until the cool-down has passed
	halfOpen         // a trial is in flight; refusing the rest
	forcedOpen       // an operator opened it: refusing until Reset
)

func (s state) String() string {
	return [...]string{"closed", "open", "half-open", "forced open"}[s]
}

// Scorer calls the fraud-scoring service through a circuit breaker that
// operators can also force open, and reset, from the admin console.
type Scorer struct {
	score func(Payment) (int, error)

	mu       sync.Mutex
	state    state
	failures int       // failed scores in a row, while closed
	openedAt time.Time // when the breaker last opened by itself
	gen      uint64    // incremented on every change of state
}

func New(score func(Payment) (int, error)) *Scorer {
	return &Scorer{score: score}
}

// set changes the state; s.mu must be held. Bumping gen tells every score
// in flight that the breaker has changed since it started.
func (s *Scorer) set(st state) {
	s.state = st
	s.gen++
}

// Score returns the service's risk score for p, from 0 to 100, or ErrOpen.
func (s *Scorer) Score(p Payment) (int, error) {
	s.mu.Lock()
	trial := false
	switch s.state {
	case open:
		if time.Since(s.openedAt) < coolDown {
			s.mu.Unlock()
			return 0, ErrOpen
		}
		s.set(halfOpen)
		trial = true
	case halfOpen, forcedOpen:
		s.mu.Unlock()
		return 0, ErrOpen
	}
	// Remember which breaker this score is evidence about. Comparing the
	// state alone isn't enough: after a ForceOpen and a Reset it's closed
	// again, but it isn't the same closed.
	gen := s.gen
	s.mu.Unlock()

	risk, err := s.score(p)

	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.gen != gen:
		// The breaker has changed since this score started (it opened, or
		// an operator forced it open or reset it): the result says
		// nothing about the breaker as it is now.
	case trial && err != nil:
		s.set(open)
		s.openedAt = time.Now()
	case trial:
		s.set(closed)
		s.failures = 0
	case err != nil:
		s.failures++
		if s.failures >= threshold {
			s.set(open)
			s.openedAt = time.Now()
		}
	default:
		s.failures = 0
	}
	return risk, err
}

// ForceOpen opens the breaker until Reset, whatever the service does.
func (s *Scorer) ForceOpen() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(forcedOpen)
}

// Reset closes the breaker and starts counting failures afresh.
func (s *Scorer) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.set(closed)
	s.failures = 0
}

// State is shown on the admin console.
func (s *Scorer) State() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.String()
}
