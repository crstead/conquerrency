package drain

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

// jobs fakes the work: each job takes took unless its context is
// cancelled, then cleanup more.
type jobs struct {
	mu        sync.Mutex
	took      time.Duration
	cleanup   time.Duration
	start     time.Time
	running   int
	most      int
	handled   []string
	cancelled []string
}

func newJobs(took time.Duration) *jobs { return &jobs{took: took, start: time.Now()} }

func (j *jobs) handle(ctx context.Context, job string) {
	j.mu.Lock()
	j.running++
	j.most = max(j.most, j.running)
	j.mu.Unlock()
	defer func() {
		j.mu.Lock()
		j.running--
		j.mu.Unlock()
	}()
	select {
	case <-time.After(j.took):
		j.mu.Lock()
		j.handled = append(j.handled, job)
		j.mu.Unlock()
	case <-ctx.Done():
		j.mu.Lock()
		j.cancelled = append(j.cancelled, job)
		j.mu.Unlock()
		time.Sleep(j.cleanup)
	}
}

func (j *jobs) state() (handled, cancelled []string, running, most int) {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.Sorted(slices.Values(j.handled)), slices.Clone(j.cancelled), j.running, j.most
}

func TestJobsAreHandledAndDrained(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJobs(time.Second)
		p := Start(2, j.handle)
		want := []string{"a", "b", "c", "d"}
		for _, job := range want {
			if err := p.Submit(job); err != nil {
				t.Fatalf("Submit(%s) = %v", job, err)
			}
		}
		if err := p.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown = %v, want nil", err)
		}
		handled, cancelled, running, most := j.state()
		if !slices.Equal(handled, want) || len(cancelled) > 0 {
			t.Errorf("handled %v, cancelled %v; want all of %v handled, none cancelled", handled, cancelled, want)
		}
		if running != 0 {
			t.Errorf("%d jobs still running when Shutdown returned", running)
		}
		if most != 2 {
			t.Errorf("%d jobs ran at once with 2 workers, want 2", most)
		}
		if d := time.Since(j.start); d != 2*time.Second {
			t.Errorf("four 1s jobs on 2 workers: Shutdown returned after %v, want 2s", d)
		}
	})
}

func TestNoMoreThanWorkersAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJobs(time.Second)
		p := Start(3, j.handle)
		var wg sync.WaitGroup
		for i := range 10 {
			wg.Go(func() {
				if err := p.Submit(fmt.Sprint(i)); err != nil {
					t.Errorf("Submit = %v", err)
				}
			})
		}
		wg.Wait()
		if err := p.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown = %v", err)
		}
		handled, _, _, most := j.state()
		if len(handled) != 10 || most != 3 {
			t.Errorf("handled %d of 10, at most %d at once; want 10, 3 at once", len(handled), most)
		}
		if d := time.Since(j.start); d != 4*time.Second {
			t.Errorf("ten 1s jobs on 3 workers took %v, want 4s", d)
		}
	})
}

func TestBlockedSubmitReturnsAtShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJobs(10 * time.Minute)
		p := Start(1, j.handle)
		if err := p.Submit("long"); err != nil {
			t.Fatalf("Submit = %v", err)
		}
		blocked := make(chan error, 1)
		go func() { blocked <- p.Submit("waiting") }()
		synctest.Wait()
		select {
		case err := <-blocked:
			t.Fatalf("Submit with every worker busy returned %v at once; it should block", err)
		default:
		}

		shut := make(chan error, 1)
		go func() { shut <- p.Shutdown(context.Background()) }()
		synctest.Wait()
		select {
		case err := <-blocked:
			if !errors.Is(err, ErrClosed) {
				t.Errorf("blocked Submit returned %v at Shutdown, want ErrClosed", err)
			}
		default:
			t.Fatal("a Submit blocked when Shutdown was called is still blocked")
		}
		if err := p.Submit("late"); !errors.Is(err, ErrClosed) {
			t.Errorf("Submit after Shutdown = %v, want ErrClosed", err)
		}
		if err := <-shut; err != nil {
			t.Errorf("Shutdown = %v, want nil", err)
		}
		if d := time.Since(j.start); d != 10*time.Minute {
			t.Errorf("Shutdown returned after %v, want 10m, when the job in progress finished", d)
		}
		if handled, _, _, _ := j.state(); !slices.Equal(handled, []string{"long"}) {
			t.Errorf("handled %v, want only the job in progress", handled)
		}
	})
}

func TestDeadlineCancelsAndWaits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		j := newJobs(time.Hour)
		j.cleanup = 500 * time.Millisecond
		p := Start(2, j.handle)
		for _, job := range []string{"a", "b"} {
			if err := p.Submit(job); err != nil {
				t.Fatalf("Submit(%s) = %v", job, err)
			}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := p.Shutdown(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want context.DeadlineExceeded", err)
		}
		_, cancelled, running, _ := j.state()
		if len(cancelled) != 2 || running != 0 {
			t.Errorf("%d jobs cancelled, %d still running when Shutdown returned; want both cancelled, none running", len(cancelled), running)
		}
		if d := time.Since(j.start); d != 3500*time.Millisecond {
			t.Errorf("Shutdown returned after %v; want 3.5s: cancel at the 3s deadline, then wait for the 500ms cleanup", d)
		}
	})
}

func TestShutdownIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := Start(4, newJobs(time.Second).handle)
		start := time.Now()
		if err := p.Shutdown(context.Background()); err != nil {
			t.Errorf("Shutdown of an idle pool = %v, want nil", err)
		}
		if d := time.Since(start); d != 0 {
			t.Errorf("Shutdown of an idle pool took %v, want at once", d)
		}
	})
}
