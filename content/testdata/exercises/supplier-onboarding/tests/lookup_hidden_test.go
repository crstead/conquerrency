package onboarding

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var acme = Company{Number: "09446231", Name: "ACME TIMBER LTD", Status: "active"}

// fake is a registry mirror that returns acme (or err) after delay, or
// gives up when ctx is done. It records when and how it returned.
type fake struct {
	name  string
	delay time.Duration
	err   error

	mu       sync.Mutex
	start    time.Time
	returned time.Duration
	gotErr   error
}

func (f *fake) mirror() Mirror {
	return Mirror{Name: f.name, Fetch: func(ctx context.Context, number string) (Company, error) {
		c, err := acme, f.err
		if err != nil {
			c = Company{}
		}
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			c, err = Company{}, ctx.Err()
		}
		f.mu.Lock()
		f.returned, f.gotErr = time.Since(f.start), err
		f.mu.Unlock()
		return c, err
	}}
}

func mirrors(fakes ...*fake) []Mirror {
	now := time.Now()
	var ms []Mirror
	for _, f := range fakes {
		f.start = now
		ms = append(ms, f.mirror())
	}
	return ms
}

func (f *fake) wasCancelledAt(t *testing.T, at time.Duration) {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.returned != at || !errors.Is(f.gotErr, context.Canceled) {
		t.Errorf("%s returned after %v with %v; want cancelled at %v, when Lookup returned", f.name, f.returned, f.gotErr, at)
	}
}

func TestFirstRecordWinsAndTheRestAreCalledOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &fake{name: "mirror-a", delay: 2 * time.Second}
		b := &fake{name: "mirror-b", delay: 25 * time.Millisecond}
		c := &fake{name: "mirror-c", delay: 3 * time.Second}
		got, err := Lookup(context.Background(), "09446231", mirrors(a, b, c))
		if got != acme || err != nil || time.Since(a.start) != 25*time.Millisecond {
			t.Errorf("Lookup = %+v, %v after %v; want %+v after 25ms", got, err, time.Since(a.start), acme)
		}
		synctest.Wait()
		a.wasCancelledAt(t, 25*time.Millisecond)
		c.wasCancelledAt(t, 25*time.Millisecond)
	})
}

func TestAFailingMirrorDoesntStopTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := &fake{name: "mirror-a", delay: 2 * time.Millisecond, err: errors.New("503 Service Unavailable")}
		b := &fake{name: "mirror-b", delay: 30 * time.Millisecond}
		c := &fake{name: "mirror-c", delay: 5 * time.Millisecond, err: errors.New("connection reset")}
		got, err := Lookup(context.Background(), "09446231", mirrors(a, b, c))
		if got != acme || err != nil || time.Since(a.start) != 30*time.Millisecond {
			t.Errorf("two mirrors fail fast, mirror-b answers at 30ms: Lookup = %+v, %v after %v; want %+v, nil after 30ms",
				got, err, time.Since(a.start), acme)
		}
		synctest.Wait()
	})
}

func TestEveryMirrorFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errA, errB, errC := errors.New("503 Service Unavailable"), errors.New("connection refused"), errors.New("read timeout")
		a := &fake{name: "mirror-a", delay: 5 * time.Millisecond, err: errA}
		b := &fake{name: "mirror-b", delay: 40 * time.Millisecond, err: errB}
		c := &fake{name: "mirror-c", delay: 20 * time.Millisecond, err: errC}
		got, err := Lookup(context.Background(), "09446231", mirrors(a, b, c))
		if got != (Company{}) || err == nil {
			t.Fatalf("every mirror failed: Lookup = %+v, %v; want an error", got, err)
		}
		for _, want := range []struct {
			err  error
			text string
		}{{errA, "mirror-a: 503 Service Unavailable"}, {errB, "mirror-b: connection refused"}, {errC, "mirror-c: read timeout"}} {
			if !errors.Is(err, want.err) || !strings.Contains(err.Error(), want.text) {
				t.Errorf("every mirror failed: Lookup's error %q doesn't wrap %q", err, want.text)
			}
		}
		if d := time.Since(a.start); d != 40*time.Millisecond {
			t.Errorf("Lookup returned after %v, want 40ms, when the last mirror failed", d)
		}
	})
}

func TestOneMirrorFails(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errA := errors.New("503 Service Unavailable")
		a := &fake{name: "mirror-a", delay: 5 * time.Millisecond, err: errA}
		_, err := Lookup(context.Background(), "09446231", mirrors(a))
		if !errors.Is(err, errA) || !strings.Contains(err.Error(), "mirror-a: 503") {
			t.Errorf("the only mirror failed: Lookup = %v, want its error", err)
		}
	})
}

func TestCallerGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
		defer cancel()
		a := &fake{name: "mirror-a", delay: time.Second}
		b := &fake{name: "mirror-b", delay: 3 * time.Millisecond, err: errors.New("503 Service Unavailable")}
		c := &fake{name: "mirror-c", delay: 2 * time.Second}
		got, err := Lookup(ctx, "09446231", mirrors(a, b, c))
		if got != (Company{}) || !errors.Is(err, context.DeadlineExceeded) || time.Since(a.start) != 35*time.Millisecond {
			t.Errorf("caller's deadline 35ms: Lookup = %+v, %v after %v; want an error wrapping DeadlineExceeded after 35ms", got, err, time.Since(a.start))
		}
		synctest.Wait()
	})
}

func TestBusyMorning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		for i := range 40 {
			wg.Go(func() {
				fakes := []*fake{
					{name: "mirror-a", delay: time.Duration(10+i%5) * time.Millisecond},
					{name: "mirror-b", delay: time.Millisecond, err: fmt.Errorf("lookup %d: 429 Too Many Requests", i)},
					{name: "mirror-c", delay: time.Duration(14-i%5) * time.Millisecond},
				}
				if got, err := Lookup(context.Background(), "09446231", mirrors(fakes...)); got != acme || err != nil {
					t.Errorf("lookup %d: Lookup = %+v, %v; want %+v, nil", i, got, err, acme)
				}
			})
		}
		wg.Wait()
	})
}
