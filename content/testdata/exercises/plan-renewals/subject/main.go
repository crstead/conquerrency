package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Plan is how a subscription renews: it's charged every Period; a
// declined charge is tried again RetryAfter later, up to Tries charges in
// all, and then the subscription is cancelled.
type Plan struct {
	Period     time.Duration
	RetryAfter time.Duration
	Tries      int
}

// Renewals charges subscriptions as their plan says.
type Renewals struct {
	plan   Plan
	charge func(id string) error
	cancel func(id string)

	mu      sync.Mutex
	stopped bool
	timers  map[string]*time.Timer
}

func NewRenewals(plan Plan, charge func(id string) error, cancel func(id string)) *Renewals {
	return &Renewals{plan: plan, charge: charge, cancel: cancel, timers: map[string]*time.Timer{}}
}

// Subscribe starts id's subscription: its first renewal is a Period from now.
func (r *Renewals) Subscribe(id string) {
	r.schedule(id, r.plan.Period, 1)
}

func (r *Renewals) schedule(id string, after time.Duration, try int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stopped {
		return
	}
	r.timers[id] = time.AfterFunc(after, func() { r.renew(id, try) })
}

func (r *Renewals) renew(id string, try int) {
	switch err := r.charge(id); {
	case err == nil:
		r.schedule(id, r.plan.Period, 1)
	case try < r.plan.Tries:
		r.schedule(id, r.plan.RetryAfter, try+1)
	default:
		r.cancel(id)
	}
}

// Stop cancels every renewal not yet due.
func (r *Renewals) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stopped = true
	for _, t := range r.timers {
		t.Stop()
	}
}

var errDeclined = errors.New("card declined")

func main() {
	done := make(chan struct{})
	tries := 0
	r := NewRenewals(Plan{Period: 100 * time.Millisecond, RetryAfter: 20 * time.Millisecond, Tries: 3},
		func(id string) error {
			tries++
			fmt.Printf("%s: charge %d declined\n", id, tries)
			return errDeclined
		},
		func(id string) {
			fmt.Printf("%s: cancelled\n", id)
			close(done)
		})
	defer r.Stop()
	r.Subscribe("sub-1")
	<-done
}
