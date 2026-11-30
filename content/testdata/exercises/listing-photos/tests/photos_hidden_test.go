package photos

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// region is a fake replica: it returns its photo (or err) delay after it's
// asked, or gives up when ctx is done. It records when it was asked and
// when and how it returned.
type region struct {
	name  string
	delay time.Duration
	err   error

	mu       sync.Mutex
	start    time.Time
	asked    []time.Duration
	returned time.Duration
	gotErr   error
}

func (g *region) replica(ctx context.Context, key string) ([]byte, error) {
	g.mu.Lock()
	g.asked = append(g.asked, time.Since(g.start))
	g.mu.Unlock()
	var photo []byte
	err := g.err
	select {
	case <-time.After(g.delay):
		if err == nil {
			photo = []byte(g.name + ":" + key)
		}
	case <-ctx.Done():
		err = ctx.Err()
	}
	g.mu.Lock()
	g.returned, g.gotErr = time.Since(g.start), err
	g.mu.Unlock()
	return photo, err
}

func store(hedge time.Duration, regions ...*region) *Store {
	s := &Store{HedgeAfter: hedge}
	now := time.Now()
	for _, g := range regions {
		g.start = now
		s.Replicas = append(s.Replicas, g.replica)
	}
	return s
}

func (g *region) check(t *testing.T, asked []time.Duration) {
	t.Helper()
	g.mu.Lock()
	defer g.mu.Unlock()
	if fmt.Sprint(g.asked) != fmt.Sprint(asked) {
		t.Errorf("%s asked at %v, want %v", g.name, g.asked, asked)
	}
}

const key = "listing/4471/front.jpg"

func TestNearestAnswersInTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		eu, de, us := &region{name: "eu", delay: 30 * time.Millisecond}, &region{name: "de", delay: 10 * time.Millisecond}, &region{name: "us", delay: 10 * time.Millisecond}
		s := store(50*time.Millisecond, eu, de, us)
		photo, err := s.Get(context.Background(), key)
		if string(photo) != "eu:"+key || err != nil || time.Since(eu.start) != 30*time.Millisecond {
			t.Errorf("Get = %q, %v after %v; want eu's photo after 30ms", photo, err, time.Since(eu.start))
		}
		synctest.Wait()
		eu.check(t, []time.Duration{0})
		de.check(t, nil)
		us.check(t, nil)
	})
}

func TestHedgesOneAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		eu := &region{name: "eu", delay: time.Second}
		de := &region{name: "de", delay: time.Second}
		us := &region{name: "us", delay: 30 * time.Millisecond}
		s := store(50*time.Millisecond, eu, de, us)
		photo, err := s.Get(context.Background(), key)
		if string(photo) != "us:"+key || err != nil || time.Since(eu.start) != 130*time.Millisecond {
			t.Errorf("Get = %q, %v after %v; want us's photo after 130ms (asked at 100ms, took 30ms)", photo, err, time.Since(eu.start))
		}
		synctest.Wait()
		eu.check(t, []time.Duration{0})
		de.check(t, []time.Duration{50 * time.Millisecond})
		us.check(t, []time.Duration{100 * time.Millisecond})
		for _, g := range []*region{eu, de} {
			g.mu.Lock()
			if g.returned != 130*time.Millisecond || !errors.Is(g.gotErr, context.Canceled) {
				t.Errorf("%s, still working when us answered, returned after %v with %v; want cancelled at 130ms", g.name, g.returned, g.gotErr)
			}
			g.mu.Unlock()
		}
	})
}

func TestFailureAsksTheNextAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		eu := &region{name: "eu", delay: 5 * time.Millisecond, err: errors.New("eu: 503 Slow Down")}
		de := &region{name: "de", delay: 20 * time.Millisecond}
		us := &region{name: "us", delay: 20 * time.Millisecond}
		s := store(50*time.Millisecond, eu, de, us)
		photo, err := s.Get(context.Background(), key)
		if string(photo) != "de:"+key || err != nil || time.Since(eu.start) != 25*time.Millisecond {
			t.Errorf("eu fails at 5ms: Get = %q, %v after %v; want de's photo after 25ms", photo, err, time.Since(eu.start))
		}
		synctest.Wait()
		de.check(t, []time.Duration{5 * time.Millisecond})
		us.check(t, nil)
	})
}

func TestEveryRegionDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errEU, errDE, errUS := errors.New("eu: connection refused"), errors.New("de: 500"), errors.New("us: connection reset")
		eu := &region{name: "eu", delay: 10 * time.Millisecond, err: errEU}
		de := &region{name: "de", delay: 70 * time.Millisecond, err: errDE}
		us := &region{name: "us", delay: 10 * time.Millisecond, err: errUS}
		s := store(50*time.Millisecond, eu, de, us)
		photo, err := s.Get(context.Background(), key)
		if photo != nil || !errors.Is(err, errEU) || !errors.Is(err, errDE) || !errors.Is(err, errUS) {
			t.Errorf("every region down: Get = %q, %v; want no photo and an error wrapping all three regions' errors", photo, err)
		}
		// eu fails at 10ms, so de is asked then; us is asked at 60ms when
		// HedgeAfter passes, and fails at 70ms; de fails at 80ms.
		if d := time.Since(eu.start); d != 80*time.Millisecond {
			t.Errorf("Get returned after %v, want 80ms, when the last region failed", d)
		}
		eu.check(t, []time.Duration{0})
		de.check(t, []time.Duration{10 * time.Millisecond})
		us.check(t, []time.Duration{60 * time.Millisecond})
	})
}

func TestSingleReplicaDown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errDown := errors.New("eu: connection refused")
		eu := &region{name: "eu", delay: time.Millisecond, err: errDown}
		photo, err := store(50*time.Millisecond, eu).Get(context.Background(), key)
		if photo != nil || !errors.Is(err, errDown) || time.Since(eu.start) != time.Millisecond {
			t.Errorf("one replica, down: Get = %q, %v after %v; want its error after 1ms", photo, err, time.Since(eu.start))
		}
	})
}

func TestCallerGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		eu := &region{name: "eu", delay: time.Second}
		de := &region{name: "de", delay: time.Second}
		s := store(50*time.Millisecond, eu, de)
		ctx, cancel := context.WithTimeout(context.Background(), 70*time.Millisecond)
		defer cancel()
		photo, err := s.Get(ctx, key)
		if photo != nil || !errors.Is(err, context.DeadlineExceeded) || time.Since(eu.start) != 70*time.Millisecond {
			t.Errorf("caller's deadline 70ms: Get = %q, %v after %v; want an error wrapping DeadlineExceeded after 70ms", photo, err, time.Since(eu.start))
		}
		synctest.Wait()
	})
}

func TestBusyPage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		for i := range 30 {
			wg.Go(func() {
				eu := &region{name: "eu", delay: time.Duration(40+i%4*10) * time.Millisecond}
				de := &region{name: "de", delay: 5 * time.Millisecond}
				s := store(50*time.Millisecond, eu, de)
				if photo, err := s.Get(context.Background(), key); photo == nil || err != nil {
					t.Errorf("photo %d: Get = %q, %v; want a photo", i, photo, err)
				}
			})
		}
		wg.Wait()
	})
}
