package loyalty

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errUnavailable = errors.New("points: 503 service unavailable")

// service is a fake points service. Each call takes delay; the first
// failFirst calls for each customer fail. It records when each customer's
// calls were made, from start.
type service struct {
	delay     time.Duration
	failFirst int
	start     time.Time

	mu    sync.Mutex
	calls map[string][]time.Duration
}

func newService(delay time.Duration, failFirst int) *service {
	return &service{delay: delay, failFirst: failFirst, start: time.Now(), calls: map[string][]time.Duration{}}
}

func (s *service) call(ctx context.Context, a Award) error {
	s.mu.Lock()
	s.calls[a.Customer] = append(s.calls[a.Customer], time.Since(s.start))
	n := len(s.calls[a.Customer])
	s.mu.Unlock()
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if n <= s.failFirst {
		return errUnavailable
	}
	return nil
}

func (s *service) of(customer string) []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.calls[customer])
}

func ms(ns ...int) []time.Duration {
	var ds []time.Duration
	for _, n := range ns {
		ds = append(ds, time.Duration(n)*time.Millisecond)
	}
	return ds
}

func TestABlipDelaysEveryAwardTheSame(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(100*time.Millisecond, 1)
		c := NewClient(s.call)
		var wg sync.WaitGroup
		for i := range 20 {
			wg.Go(func() {
				a := Award{Customer: fmt.Sprintf("cust-%02d", i), Points: 50}
				if err := c.Award(context.Background(), a); err != nil {
					t.Errorf("Award(%s) = %v, want nil", a.Customer, err)
				}
			})
		}
		wg.Wait()
		for i := range 20 {
			cust := fmt.Sprintf("cust-%02d", i)
			if got, want := s.of(cust), ms(0, 1100); !slices.Equal(got, want) {
				t.Errorf("20 awards at once, each failing once: %s was called at %v, want %v (a 1s wait after its own failure)", cust, got, want)
			}
		}
	})
}

func TestAwardBacksOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(0, 3)
		c := NewClient(s.call)
		if err := c.Award(context.Background(), Award{"ana", 10}); err != nil {
			t.Fatalf("Award = %v, want nil on the fourth try", err)
		}
		if got, want := s.of("ana"), ms(0, 1000, 3000, 7000); !slices.Equal(got, want) {
			t.Errorf("called at %v, want %v", got, want)
		}
	})
}

func TestAwardGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(0, 10)
		c := NewClient(s.call)
		start := time.Now()
		err := c.Award(context.Background(), Award{"bo", 10})
		if !errors.Is(err, errUnavailable) {
			t.Fatalf("Award = %v, want it to wrap the service's error", err)
		}
		if got, want := s.of("bo"), ms(0, 1000, 3000, 7000); !slices.Equal(got, want) {
			t.Errorf("called at %v, want %v", got, want)
		}
		if d := time.Since(start); d != 7*time.Second {
			t.Errorf("the last try failed at 7s, but Award returned at %v", d)
		}
	})
}

func TestAwardsDontSlowEachOtherDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(0, 0)
		s.failFirst = 3
		c := NewClient(s.call)
		var wg sync.WaitGroup
		wg.Go(func() { c.Award(context.Background(), Award{"cy", 10}) })
		wg.Go(func() {
			time.Sleep(2 * time.Second)
			c.Award(context.Background(), Award{"dee", 10})
		})
		wg.Wait()
		if got, want := s.of("cy"), ms(0, 1000, 3000, 7000); !slices.Equal(got, want) {
			t.Errorf("cy was called at %v, want %v", got, want)
		}
		if got, want := s.of("dee"), ms(2000, 3000, 5000, 9000); !slices.Equal(got, want) {
			t.Errorf("dee, starting at 2s while cy was retrying, was called at %v, want %v", got, want)
		}
	})
}

func TestManyFailuresStayCapped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(0, 2)
		c := NewClient(s.call)
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() { c.Award(context.Background(), Award{fmt.Sprintf("c%d", i), 1}) })
		}
		wg.Wait()
		for i := range 50 {
			cust := fmt.Sprintf("c%d", i)
			if got, want := s.of(cust), ms(0, 1000, 3000); !slices.Equal(got, want) {
				t.Fatalf("50 awards at once, each failing twice: %s was called at %v, want %v", cust, got, want)
			}
		}
	})
}

func TestCancelWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newService(0, 10)
		c := NewClient(s.call)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(2*time.Second, cancel)
		start := time.Now()
		err := c.Award(ctx, Award{"eve", 10})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Award = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("cancelled at 2s, Award returned at %v", d)
		}
		if got, want := s.of("eve"), ms(0, 1000); !slices.Equal(got, want) {
			t.Errorf("called at %v, want %v", got, want)
		}
	})
}
