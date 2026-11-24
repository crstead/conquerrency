package statements

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// storage fakes renders: each account takes its own time, and records
// whether its context was cancelled and when it returned.
type storage struct {
	mu        sync.Mutex
	took      map[string]time.Duration // missing: hangs until cancelled
	cleanup   time.Duration            // after a cancel, before returning
	start     time.Time
	running   int
	cancelled map[string]time.Duration
	finished  map[string]time.Duration
}

func newStorage(took map[string]time.Duration) *storage {
	return &storage{took: took, start: time.Now(), cancelled: map[string]time.Duration{}, finished: map[string]time.Duration{}}
}

func (s *storage) render(ctx context.Context, account string) error {
	s.mu.Lock()
	s.running++
	d, ok := s.took[account]
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.running--
		s.finished[account] = time.Since(s.start)
		s.mu.Unlock()
	}()
	var timeout <-chan time.Time
	if ok {
		timeout = time.After(d)
	}
	select {
	case <-timeout:
		return nil
	case <-ctx.Done():
		s.mu.Lock()
		s.cancelled[account] = time.Since(s.start)
		s.mu.Unlock()
		time.Sleep(s.cleanup)
		return ctx.Err()
	}
}

func (s *storage) runningNow() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func startAll(t *testing.T, r *Renderer, accounts ...string) {
	t.Helper()
	for _, a := range accounts {
		if err := r.Start(a); err != nil {
			t.Fatalf("Start(%s) = %v", a, err)
		}
	}
}

func TestShutdownLetsRendersFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newStorage(map[string]time.Duration{"a": 2 * time.Second, "b": 5 * time.Second})
		r := NewRenderer(s.render)
		startAll(t, r, "a", "b")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		err := r.Shutdown(ctx)
		if err != nil {
			t.Errorf("Shutdown = %v, want nil: both renders finish within the deadline", err)
		}
		if d := time.Since(s.start); d != 5*time.Second {
			t.Errorf("Shutdown returned after %v, want 5s, as soon as the last render finished", d)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if len(s.cancelled) > 0 {
			t.Errorf("renders were cancelled (%v) though they finished well within the deadline", s.cancelled)
		}
	})
}

func TestShutdownCancelsAtDeadlineAndWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newStorage(map[string]time.Duration{"quick": time.Second})
		s.cleanup = 500 * time.Millisecond
		r := NewRenderer(s.render)
		startAll(t, r, "quick", "hung")
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := r.Shutdown(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want context.DeadlineExceeded", err)
		}
		if n := s.runningNow(); n != 0 {
			t.Errorf("%d render(s) still running when Shutdown returned", n)
		}
		if d := time.Since(s.start); d != 3500*time.Millisecond {
			t.Errorf("Shutdown returned after %v; want 3.5s: cancel at the 3s deadline, then wait for the hung render's 500ms cleanup", d)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if at, ok := s.cancelled["hung"]; !ok || at != 3*time.Second {
			t.Errorf("the hung render's context was cancelled at %v (cancelled: %v), want at the 3s deadline", at, ok)
		}
		if _, ok := s.cancelled["quick"]; ok {
			t.Error("the quick render was cancelled though it finished at 1s")
		}
	})
}

func TestShutdownWithContextAlreadyDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newStorage(nil)
		r := NewRenderer(s.render)
		startAll(t, r, "hung")
		synctest.Wait()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		err := r.Shutdown(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Shutdown with a cancelled ctx = %v, want context.Canceled", err)
		}
		if d := time.Since(s.start); d != 0 {
			t.Errorf("Shutdown with ctx already done returned after %v, want at once", d)
		}
		if n := s.runningNow(); n != 0 {
			t.Errorf("%d render(s) still running when Shutdown returned", n)
		}
	})
}

func TestStartAfterShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newStorage(map[string]time.Duration{"a": 2 * time.Second})
		r := NewRenderer(s.render)
		startAll(t, r, "a")
		done := make(chan error)
		go func() { done <- r.Shutdown(context.Background()) }()
		time.Sleep(time.Second) // Shutdown is waiting for a
		if err := r.Start("late"); !errors.Is(err, ErrClosed) {
			t.Errorf("Start during Shutdown = %v, want ErrClosed", err)
		}
		if err := <-done; err != nil {
			t.Errorf("Shutdown = %v, want nil", err)
		}
		if err := r.Start("later"); !errors.Is(err, ErrClosed) {
			t.Errorf("Start after Shutdown = %v, want ErrClosed", err)
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if _, ok := s.finished["late"]; ok {
			t.Error("a render started after Shutdown was called ran")
		}
	})
}

func TestShutdownIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRenderer(newStorage(nil).render)
		start := time.Now()
		if err := r.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown with nothing running = %v, want nil", err)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("Shutdown with nothing running took %v, want at once", d)
		}
	})
}
