package webhook

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// endpoint records deliveries and how many run at once.
type endpoint struct {
	mu        sync.Mutex
	took      time.Duration
	delivered []string
	running   int
	most      int
}

func (ep *endpoint) deliver(e Event) {
	ep.mu.Lock()
	ep.running++
	ep.most = max(ep.most, ep.running)
	ep.mu.Unlock()
	time.Sleep(ep.took)
	ep.mu.Lock()
	ep.running--
	ep.delivered = append(ep.delivered, e.ID)
	ep.mu.Unlock()
}

func (ep *endpoint) state() (delivered []string, running, most int) {
	ep.mu.Lock()
	defer ep.mu.Unlock()
	return slices.Clone(ep.delivered), ep.running, ep.most
}

func ids(n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("evt-%d", i))
	}
	return out
}

func TestShutdownDrainsQueueAndInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ep := &endpoint{took: time.Second}
		r := NewRelay(2, 10, ep.deliver)
		want := ids(5)
		for _, id := range want {
			if err := r.Submit(Event{ID: id}); err != nil {
				t.Fatalf("Submit(%s) = %v", id, err)
			}
		}
		start := time.Now()
		r.Shutdown()
		got, running, most := ep.state()
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("when Shutdown returned, delivered %q; want all of %q", got, want)
		}
		if running != 0 {
			t.Errorf("when Shutdown returned, %d deliveries were still running", running)
		}
		if most > 2 {
			t.Errorf("%d deliveries ran at once with 2 workers", most)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("5 one-second deliveries with 2 workers: Shutdown returned after %v, want 3s", d)
		}
	})
}

func TestSubmitErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		block := make(chan struct{})
		r := NewRelay(1, 2, func(Event) { <-block })
		if err := r.Submit(Event{ID: "a"}); err != nil {
			t.Fatalf("Submit(a) = %v", err)
		}
		synctest.Wait() // the worker has taken a
		for _, id := range []string{"b", "c"} {
			if err := r.Submit(Event{ID: id}); err != nil {
				t.Fatalf("Submit(%s) = %v, want nil (queue has room for 2)", id, err)
			}
		}
		if err := r.Submit(Event{ID: "d"}); !errors.Is(err, ErrFull) {
			t.Errorf("Submit with the queue full = %v, want ErrFull", err)
		}
		done := make(chan struct{})
		go func() {
			r.Shutdown()
			close(done)
		}()
		synctest.Wait()
		if err := r.Submit(Event{ID: "e"}); !errors.Is(err, ErrClosed) {
			t.Errorf("Submit after Shutdown = %v, want ErrClosed", err)
		}
		select {
		case <-done:
			t.Error("Shutdown returned while a delivery was still running")
		default:
		}
		close(block)
		<-done
	})
}

func TestEveryShutdownCallWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ep := &endpoint{took: 2 * time.Second}
		r := NewRelay(1, 10, ep.deliver)
		for _, id := range ids(2) {
			if err := r.Submit(Event{ID: id}); err != nil {
				t.Fatalf("Submit(%s) = %v", id, err)
			}
		}
		start := time.Now()
		var wg sync.WaitGroup
		returned := make([]time.Duration, 3)
		for i := range returned {
			wg.Go(func() {
				r.Shutdown()
				returned[i] = time.Since(start)
			})
		}
		wg.Wait()
		for i, d := range returned {
			if d != 4*time.Second {
				t.Errorf("Shutdown call %d of 3 (at the same time) returned after %v; want 4s, once both events were delivered", i+1, d)
			}
		}
		start = time.Now()
		r.Shutdown()
		if d := time.Since(start); d != 0 {
			t.Errorf("Shutdown on a relay already shut down took %v, want at once", d)
		}
	})
}

func TestShutdownIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ep := &endpoint{took: time.Second}
		r := NewRelay(3, 5, ep.deliver)
		start := time.Now()
		r.Shutdown()
		if d := time.Since(start); d != 0 {
			t.Errorf("Shutdown on an idle relay took %v, want at once", d)
		}
	})
}
