package rates

import (
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var parcel = Parcel{Grams: 800, Postcode: "LS1 4AP"}

// fake is a carrier whose answers the test controls.
type fake struct {
	mu    sync.Mutex
	calls int
	fail  bool
	took  time.Duration
	cents int
}

func (f *fake) carrier(name string) Carrier {
	return Carrier{Name: name, Quote: func(Parcel) (int, error) {
		f.mu.Lock()
		f.calls++
		fail, took, cents := f.fail, f.took, f.cents
		f.mu.Unlock()
		time.Sleep(took)
		if fail {
			return 0, errors.New("502 bad gateway")
		}
		return cents, nil
	}}
}

func (f *fake) set(fail bool) {
	f.mu.Lock()
	f.fail = fail
	f.mu.Unlock()
}

func (f *fake) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func TestCheapestPicksLowest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, c := &fake{cents: 720}, &fake{cents: 515}, &fake{cents: 990}
		s := NewShopper(a.carrier("a"), b.carrier("b"), c.carrier("c"))
		name, cents, err := s.Cheapest(parcel)
		if err != nil || name != "b" || cents != 515 {
			t.Errorf("Cheapest = %q, %d, %v; want b, 515", name, cents, err)
		}
		b.set(true)
		name, cents, err = s.Cheapest(parcel)
		if err != nil || name != "a" || cents != 720 {
			t.Errorf("with b failing, Cheapest = %q, %d, %v; want a, 720", name, cents, err)
		}
	})
}

func TestNoQuote(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &fake{fail: true}
		s := NewShopper(a.carrier("a"))
		if _, _, err := s.Cheapest(parcel); !errors.Is(err, ErrNoQuote) {
			t.Errorf("Cheapest = %v, want ErrNoQuote", err)
		}
	})
}

func TestOpensAfterThreeInARow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := &fake{fail: true}, &fake{cents: 400}
		s := NewShopper(a.carrier("a"), b.carrier("b"))
		// fail, fail, success, fail, fail: never 3 in a row.
		s.Cheapest(parcel)
		s.Cheapest(parcel)
		a.set(false)
		s.Cheapest(parcel)
		a.set(true)
		s.Cheapest(parcel)
		s.Cheapest(parcel)
		if n := a.count(); n != 5 {
			t.Fatalf("a asked %d times, want 5", n)
		}
		s.Cheapest(parcel) // the third in a row: opens
		time.Sleep(29 * time.Second)
		for range 4 {
			if _, _, err := s.Cheapest(parcel); err != nil {
				t.Errorf("Cheapest = %v, want b's quote", err)
			}
		}
		if n := a.count(); n != 6 {
			t.Errorf("a asked %d times; want 6, none while its breaker was open", n)
		}
	})
}

func TestTrialOutcome(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := &fake{fail: true}, &fake{cents: 400}
		s := NewShopper(a.carrier("a"), b.carrier("b"))
		for range 3 {
			s.Cheapest(parcel)
		}
		time.Sleep(30 * time.Second)
		s.Cheapest(parcel) // failed trial: open again from now
		if n := a.count(); n != 4 {
			t.Fatalf("a asked %d times, want 4 (3 and a trial)", n)
		}
		time.Sleep(29 * time.Second)
		s.Cheapest(parcel)
		if n := a.count(); n != 4 {
			t.Fatalf("a asked 29s after a failed trial; want its cool-down to start over")
		}
		time.Sleep(time.Second)
		a.set(false)
		s.Cheapest(parcel) // successful trial: closed, count 0
		if n := a.count(); n != 5 {
			t.Fatalf("a asked %d times, want 5 (a second trial 30s after the first failed)", n)
		}
		a.set(true)
		s.Cheapest(parcel)
		s.Cheapest(parcel)
		if n := a.count(); n != 7 {
			t.Errorf("after a successful trial, a asked %d times, want 7: the breaker should be closed", n)
		}
		s.Cheapest(parcel)
		s.Cheapest(parcel)
		if n := a.count(); n != 8 {
			t.Errorf("a asked %d times, want 8: 3 failures after the trial should open it again", n)
		}
	})
}

func TestOneTrialAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := &fake{fail: true}, &fake{cents: 400}
		s := NewShopper(a.carrier("a"), b.carrier("b"))
		for range 3 {
			s.Cheapest(parcel)
		}
		time.Sleep(30 * time.Second)
		a.mu.Lock()
		a.fail, a.took, a.calls = false, 5*time.Second, 0
		a.mu.Unlock()
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				time.Sleep(time.Duration(i) * 200 * time.Millisecond)
				if _, _, err := s.Cheapest(parcel); err != nil {
					t.Errorf("Cheapest = %v, want a quote", err)
				}
			})
		}
		wg.Wait()
		if n := a.count(); n != 1 {
			t.Errorf("a asked %d times during its 5s trial, want 1", n)
		}
		s.Cheapest(parcel)
		if n := a.count(); n != 2 {
			t.Errorf("after the trial succeeded, a wasn't asked")
		}
	})
}

// A quote that started while the breaker was closed fails after the
// breaker opened: it mustn't restart the cool-down.
func TestStaleQuoteChangesNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := &fake{fail: true}, &fake{cents: 400}
		s := NewShopper(a.carrier("a"), b.carrier("b"))
		a.mu.Lock()
		a.took = 20 * time.Second
		a.mu.Unlock()
		done := make(chan struct{})
		go func() {
			defer close(done)
			s.Cheapest(parcel) // fails at 20s
		}()
		time.Sleep(time.Second)
		a.mu.Lock()
		a.took = 0
		a.mu.Unlock()
		for range 3 {
			s.Cheapest(parcel) // opens at 1s
		}
		<-done
		time.Sleep(11 * time.Second) // now 31s
		s.Cheapest(parcel)
		if n := a.count(); n != 5 {
			t.Errorf("a asked %d times, want 5: a trial 30s after the breaker opened, whatever ended in between", n)
		}
	})
}

// While a's breaker is closed, quotes to it run at the same time.
func TestClosedQuotesRunTogether(t *testing.T) {
	const n = 5
	var mu sync.Mutex
	in := 0
	all := make(chan struct{})
	a := Carrier{Name: "a", Quote: func(Parcel) (int, error) {
		mu.Lock()
		in++
		if in == n {
			close(all)
		}
		mu.Unlock()
		select {
		case <-all:
		case <-time.After(time.Second):
		}
		return 500, nil
	}}
	s := NewShopper(a)
	start := time.Now()
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() { s.Cheapest(parcel) })
	}
	wg.Wait()
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("%d quotes to a closed breaker took %v; they should run at the same time", n, d.Round(100*time.Millisecond))
	}
}
