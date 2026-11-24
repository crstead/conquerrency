package gateway

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("503 service unavailable")

// config is a fake config service that counts loads per upstream.
type config struct {
	mu    sync.Mutex
	loads map[string]int
	took  time.Duration
	set   map[string]Settings
}

func newConfig(took time.Duration) *config {
	return &config{loads: map[string]int{}, took: took, set: map[string]Settings{
		"payments": {Threshold: 5, CoolDown: 30 * time.Second},
		"shipping": {Threshold: 2, CoolDown: time.Minute},
	}}
}

func (c *config) load(up string) Settings {
	c.mu.Lock()
	c.loads[up]++
	c.mu.Unlock()
	time.Sleep(c.took)
	return c.set[up]
}

func (c *config) count(up string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loads[up]
}

// A burst of requests to an upstream nobody has used yet, all failing:
// they share one breaker, which opens.
func TestFirstBurstSharesOneBreaker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newConfig(time.Second)
		g := New(c.load)
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() { g.Do("payments", func() error { return errDown }) })
		}
		wg.Wait()
		if got := g.State("payments"); got != "open" {
			t.Errorf("after 10 failures with a threshold of 5, State = %q, want open", got)
		}
		var called atomic.Bool
		if err := g.Do("payments", func() error { called.Store(true); return nil }); !errors.Is(err, ErrOpen) || called.Load() {
			t.Errorf("Do after the burst = %v (upstream called: %v), want ErrOpen without calling it", err, called.Load())
		}
		if n := c.count("payments"); n != 1 {
			t.Errorf("settings for payments loaded %d times, want once", n)
		}
	})
}

// Requests that come in while an upstream's settings are loading wait for
// them, and count towards the same breaker.
func TestRequestsDuringLoad(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newConfig(time.Second)
		g := New(c.load)
		var wg sync.WaitGroup
		start := time.Now()
		for i := range 2 {
			wg.Go(func() {
				time.Sleep(time.Duration(i) * 500 * time.Millisecond)
				g.Do("shipping", func() error {
					if d := time.Since(start); d != time.Second {
						t.Errorf("request %d sent at %v, want 1s (once the settings had loaded)", i, d)
					}
					return errDown
				})
			})
		}
		wg.Wait()
		if got := g.State("shipping"); got != "open" {
			t.Errorf("after 2 failures with a threshold of 2, State = %q, want open", got)
		}
		if n := c.count("shipping"); n != 1 {
			t.Errorf("settings for shipping loaded %d times, want once", n)
		}
	})
}

func TestUpstreamsAreSeparate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newConfig(0)
		g := New(c.load)
		for range 2 {
			g.Do("shipping", func() error { return errDown })
		}
		for range 4 {
			g.Do("payments", func() error { return errDown })
		}
		if s, p := g.State("shipping"), g.State("payments"); s != "open" || p != "closed" {
			t.Errorf("State = shipping %q, payments %q; want open, closed", s, p)
		}
		if err := g.Do("payments", func() error { return nil }); err != nil {
			t.Errorf("Do(payments) = %v, want nil", err)
		}
	})
}

func TestTrial(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newConfig(0)
		g := New(c.load)
		for range 5 {
			g.Do("payments", func() error { return errDown })
		}
		time.Sleep(29 * time.Second)
		if err := g.Do("payments", func() error { return nil }); !errors.Is(err, ErrOpen) {
			t.Fatalf("Do 29s after opening = %v, want ErrOpen", err)
		}
		time.Sleep(time.Second)
		var calls atomic.Int32
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				g.Do("payments", func() error {
					calls.Add(1)
					time.Sleep(2 * time.Second)
					return nil
				})
			})
		}
		synctest.Wait()
		if got := g.State("payments"); got != "half-open" {
			t.Errorf("during the trial, State = %q, want half-open", got)
		}
		wg.Wait()
		if n := calls.Load(); n != 1 {
			t.Errorf("%d requests went through after the cool-down, want 1 trial", n)
		}
		if got := g.State("payments"); got != "closed" {
			t.Errorf("after a successful trial, State = %q, want closed", got)
		}
	})
}

// While one upstream's settings are loading (until the test lets the load
// finish), requests to other upstreams and the status page don't wait.
func TestLoadHoldsUpNoOtherUpstream(t *testing.T) {
	release := make(chan struct{})
	loading := make(chan struct{})
	g := New(func(up string) Settings {
		if up == "shipping" {
			close(loading)
			<-release
		}
		return Settings{Threshold: 3, CoolDown: time.Minute}
	})
	g.Do("payments", func() error { return nil })
	waiting := make(chan struct{})
	go func() {
		defer close(waiting)
		g.Do("shipping", func() error { return nil })
	}()
	<-loading
	others := make(chan struct{})
	go func() {
		defer close(others)
		g.Do("payments", func() error { return nil })
		g.Do("tracking", func() error { return nil })
		g.State("shipping")
	}()
	select {
	case <-others:
	case <-time.After(time.Second):
		t.Error("requests to other upstreams, or State, waited for an upstream's settings to load")
	}
	close(release)
	<-others
	<-waiting
}

func TestRequestsRunTogether(t *testing.T) {
	const n = 5
	g := New(func(string) Settings { return Settings{Threshold: 3, CoolDown: time.Minute} })
	g.Do("payments", func() error { return nil })
	var in atomic.Int32
	all := make(chan struct{})
	start := time.Now()
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			g.Do("payments", func() error {
				if in.Add(1) == n {
					close(all)
				}
				select {
				case <-all:
				case <-time.After(time.Second):
				}
				return nil
			})
		})
	}
	wg.Wait()
	if d := time.Since(start); d > 500*time.Millisecond {
		t.Errorf("%d requests to a closed breaker took %v; they should run at the same time", n, d.Round(100*time.Millisecond))
	}
}
