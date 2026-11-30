package resolver

import (
	"context"
	"errors"
	"net/netip"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var (
	addr7   = netip.MustParseAddr("10.0.0.7")
	addr9   = netip.MustParseAddr("10.0.0.9")
	errNX   = errors.New("upstream 1: SERVFAIL")
	errDown = errors.New("upstream 2: connection refused")
	errSlow = errors.New("upstream 3: i/o timeout")
)

// fake is an upstream that answers addr (or fails with err) after delay,
// or gives up when ctx is done. It records when and how it returned.
type fake struct {
	addr  netip.Addr
	err   error
	delay time.Duration

	mu       sync.Mutex
	returned time.Duration
	gotErr   error
}

func (f *fake) upstream(start time.Time) Upstream {
	return func(ctx context.Context, name string) (netip.Addr, error) {
		addr, err := f.addr, f.err
		select {
		case <-time.After(f.delay):
		case <-ctx.Done():
			addr, err = netip.Addr{}, ctx.Err()
		}
		f.mu.Lock()
		f.returned, f.gotErr = time.Since(start), err
		f.mu.Unlock()
		return addr, err
	}
}

func upstreams(start time.Time, fakes ...*fake) []Upstream {
	var us []Upstream
	for _, f := range fakes {
		us = append(us, f.upstream(start))
	}
	return us
}

func TestFirstAddressWinsAndLosersFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		fakes := []*fake{
			{addr: addr9, delay: 40 * time.Millisecond},
			{addr: addr7, delay: 15 * time.Millisecond},
			{addr: addr9, delay: 70 * time.Millisecond},
			{addr: addr9, delay: 25 * time.Millisecond},
		}
		addr, err := Resolve(context.Background(), "intranet.example", upstreams(start, fakes...))
		if addr != addr7 || err != nil || time.Since(start) != 15*time.Millisecond {
			t.Errorf("Resolve = %v, %v after %v; want 10.0.0.7, nil after 15ms", addr, err, time.Since(start))
		}
		// When this function returns, synctest fails the test if any
		// goroutine Resolve started is still stuck.
		synctest.Wait()
	})
}

func TestLosersAreCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		fakes := []*fake{
			{addr: addr9, delay: 5 * time.Second},
			{addr: addr7, delay: 20 * time.Millisecond},
			{addr: addr9, delay: 5 * time.Second},
		}
		if addr, err := Resolve(context.Background(), "intranet.example", upstreams(start, fakes...)); addr != addr7 || err != nil {
			t.Fatalf("Resolve = %v, %v; want 10.0.0.7, nil", addr, err)
		}
		synctest.Wait()
		for i, f := range []*fake{fakes[0], fakes[2]} {
			f.mu.Lock()
			if f.returned != 20*time.Millisecond || !errors.Is(f.gotErr, context.Canceled) {
				t.Errorf("losing upstream %d returned after %v with %v; want cancelled at 20ms, when Resolve returned", i+1, f.returned, f.gotErr)
			}
			f.mu.Unlock()
		}
	})
}

func TestFailuresDontDecide(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		fakes := []*fake{
			{err: errNX, delay: time.Millisecond},
			{err: errDown, delay: 2 * time.Millisecond},
			{addr: addr7, delay: 30 * time.Millisecond},
			{addr: addr9, delay: 90 * time.Millisecond},
		}
		addr, err := Resolve(context.Background(), "intranet.example", upstreams(start, fakes...))
		if addr != addr7 || err != nil || time.Since(start) != 30*time.Millisecond {
			t.Errorf("two upstreams fail fast, one answers at 30ms: Resolve = %v, %v after %v; want 10.0.0.7, nil after 30ms", addr, err, time.Since(start))
		}
		synctest.Wait()
	})
}

func TestAllFail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		fakes := []*fake{
			{err: errNX, delay: 5 * time.Millisecond},
			{err: errDown, delay: time.Millisecond},
			{err: errSlow, delay: 50 * time.Millisecond},
		}
		addr, err := Resolve(context.Background(), "intranet.example", upstreams(start, fakes...))
		if addr.IsValid() || !errors.Is(err, errNX) || !errors.Is(err, errDown) || !errors.Is(err, errSlow) {
			t.Errorf("every upstream failed: Resolve = %v, %v; want no address and an error wrapping all three", addr, err)
		}
		if d := time.Since(start); d != 50*time.Millisecond {
			t.Errorf("Resolve returned after %v, want 50ms, when the last upstream failed", d)
		}
	})
}

func TestCallerGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		fakes := []*fake{
			{addr: addr7, delay: time.Second},
			{addr: addr7, delay: 2 * time.Second},
		}
		addr, err := Resolve(ctx, "intranet.example", upstreams(start, fakes...))
		if addr.IsValid() || !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != 30*time.Millisecond {
			t.Errorf("caller's deadline 30ms: Resolve = %v, %v after %v; want an error wrapping DeadlineExceeded after 30ms", addr, err, time.Since(start))
		}
	})
}

func TestBusyNetwork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				start := time.Now()
				fakes := []*fake{
					{addr: addr7, delay: time.Duration(10+i%3) * time.Millisecond},
					{addr: addr7, delay: time.Duration(12-i%3) * time.Millisecond},
					{err: errDown, delay: time.Millisecond},
				}
				if addr, err := Resolve(context.Background(), "intranet.example", upstreams(start, fakes...)); addr != addr7 || err != nil {
					t.Errorf("query %d: Resolve = %v, %v; want 10.0.0.7, nil", i, addr, err)
				}
			})
		}
		wg.Wait()
	})
}
