package kitchen

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// line fakes the cooks: each ticket takes took, unless the cooking context
// is cancelled first.
type line struct {
	mu        sync.Mutex
	took      time.Duration
	start     time.Time
	cooked    []int
	cancelled []int
	running   int
}

func newLine(took time.Duration) *line { return &line{took: took, start: time.Now()} }

func (l *line) cook(ctx context.Context, t Ticket) {
	l.mu.Lock()
	l.running++
	l.mu.Unlock()
	select {
	case <-time.After(l.took):
		l.mu.Lock()
		l.cooked = append(l.cooked, t.Table)
		l.mu.Unlock()
	case <-ctx.Done():
		l.mu.Lock()
		l.cancelled = append(l.cancelled, t.Table)
		l.mu.Unlock()
	}
	l.mu.Lock()
	l.running--
	l.mu.Unlock()
}

func (l *line) state() (cooked, cancelled []int, running int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.cooked), slices.Clone(l.cancelled), l.running
}

func submit(t *testing.T, k *Kitchen, table int) {
	t.Helper()
	if err := k.Submit(context.Background(), Ticket{Table: table}); err != nil {
		t.Fatalf("Submit(table %d) = %v", table, err)
	}
}

func TestWaitingSubmitAtClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLine(10 * time.Minute)
		k := Open(1, 1, l.cook)
		submit(t, k, 1)
		synctest.Wait() // the station is cooking table 1
		submit(t, k, 2) // on the rail, which is now full

		type result struct {
			err error
			at  time.Duration
		}
		waiting := make(chan result, 1)
		go func() {
			err := k.Submit(context.Background(), Ticket{Table: 3})
			waiting <- result{err, time.Since(l.start)}
		}()
		synctest.Wait() // table 3 is waiting for room

		closed := make(chan error, 1)
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
			defer cancel()
			closed <- k.Close(ctx)
		}()
		synctest.Wait()
		var r result
		select {
		case r = <-waiting:
		default:
			t.Fatal("a Submit waiting for room when Close was called is still waiting: it should return at once")
		}
		if r.err != nil && !errors.Is(r.err, ErrClosed) {
			t.Errorf("the waiting Submit returned %v, want nil or ErrClosed", r.err)
		}
		if r.at != 0 {
			t.Errorf("the waiting Submit returned %v after Close was called, want at once", r.at)
		}
		if err := <-closed; err != nil {
			t.Errorf("Close = %v, want nil", err)
		}
		cooked, _, _ := l.state()
		want := []int{1, 2}
		if r.err == nil {
			want = append(want, 3)
		}
		if !slices.Equal(cooked, want) {
			t.Errorf("cooked tables %v when Close returned, want %v", cooked, want)
		}
	})
}

func TestSubmitAfterClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLine(time.Minute)
		k := Open(2, 2, l.cook)
		submit(t, k, 1)
		if err := k.Close(context.Background()); err != nil {
			t.Fatalf("Close = %v", err)
		}
		if err := k.Submit(context.Background(), Ticket{Table: 2}); !errors.Is(err, ErrClosed) {
			t.Errorf("Submit after Close = %v, want ErrClosed", err)
		}
		if cooked, _, _ := l.state(); !slices.Equal(cooked, []int{1}) {
			t.Errorf("cooked %v, want [1]", cooked)
		}
	})
}

func TestSubmitGivesUpWithItsContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLine(10 * time.Minute)
		k := Open(1, 1, l.cook)
		submit(t, k, 1)
		synctest.Wait()
		submit(t, k, 2)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := k.Submit(ctx, Ticket{Table: 3}); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Submit with a full rail and a 30s ctx = %v, want context.DeadlineExceeded", err)
		}
		if d := time.Since(l.start); d != 30*time.Second {
			t.Errorf("Submit gave up after %v, want 30s", d)
		}
		if err := k.Close(context.Background()); err != nil {
			t.Errorf("Close = %v", err)
		}
	})
}

func TestCloseDeadlineDropsTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLine(10 * time.Minute)
		k := Open(1, 3, l.cook)
		for table := 1; table <= 3; table++ {
			submit(t, k, table)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		err := k.Close(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Close = %v, want context.DeadlineExceeded", err)
		}
		if d := time.Since(l.start); d != 15*time.Minute {
			t.Errorf("Close returned after %v, want at the 15m deadline", d)
		}
		cooked, cancelled, running := l.state()
		if !slices.Equal(cooked, []int{1}) || !slices.Equal(cancelled, []int{2}) || running != 0 {
			t.Errorf("cooked %v, cancelled %v, still cooking %d; want table 1 cooked, 2 cancelled at the deadline, 3 never started, nothing still cooking",
				cooked, cancelled, running)
		}
	})
}

func TestTabletsRacingClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLine(time.Minute)
		k := Open(3, 2, l.cook)
		var wg sync.WaitGroup
		var mu sync.Mutex
		var accepted []int
		for table := range 30 {
			wg.Go(func() {
				time.Sleep(time.Duration(table%10) * 20 * time.Second)
				err := k.Submit(context.Background(), Ticket{Table: table})
				switch {
				case err == nil:
					mu.Lock()
					accepted = append(accepted, table)
					mu.Unlock()
				case !errors.Is(err, ErrClosed):
					t.Errorf("Submit(table %d) = %v, want nil or ErrClosed", table, err)
				}
			})
		}
		time.Sleep(90 * time.Second)
		if err := k.Close(context.Background()); err != nil {
			t.Errorf("Close = %v", err)
		}
		cooked, _, _ := l.state()
		wg.Wait()
		slices.Sort(cooked)
		slices.Sort(accepted)
		if !slices.Equal(cooked, accepted) {
			t.Errorf("Submit accepted tables %v, but %v were cooked when Close returned", accepted, cooked)
		}
	})
}
