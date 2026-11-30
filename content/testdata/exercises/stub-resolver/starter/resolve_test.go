package resolver

import (
	"context"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"
)

// upstream answers addr after delay, or gives up when ctx is done.
func upstream(addr string, delay time.Duration) Upstream {
	return func(ctx context.Context, name string) (netip.Addr, error) {
		select {
		case <-time.After(delay):
			return netip.MustParseAddr(addr), nil
		case <-ctx.Done():
			return netip.Addr{}, ctx.Err()
		}
	}
}

func TestFastestUpstreamAnswers(t *testing.T) {
	// synctest runs this on a fake clock, and fails it if any goroutine is
	// still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		addr, err := Resolve(context.Background(), "intranet.example", []Upstream{
			upstream("10.0.0.7", 30*time.Millisecond),
			upstream("10.0.0.7", 10*time.Millisecond),
			upstream("10.0.0.7", 50*time.Millisecond),
		})
		if addr != netip.MustParseAddr("10.0.0.7") || err != nil {
			t.Errorf("Resolve = %v, %v; want 10.0.0.7, nil", addr, err)
		}
		if d := time.Since(start); d != 10*time.Millisecond {
			t.Errorf("Resolve returned after %v, want 10ms (the fastest upstream)", d)
		}
	})
}
