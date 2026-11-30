package onboarding

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// mirror returns c after delay, or gives up when ctx is done.
func mirror(name string, c Company, delay time.Duration) Mirror {
	return Mirror{Name: name, Fetch: func(ctx context.Context, number string) (Company, error) {
		select {
		case <-time.After(delay):
			return c, nil
		case <-ctx.Done():
			return Company{}, ctx.Err()
		}
	}}
}

func TestFastestMirrorAnswers(t *testing.T) {
	// synctest runs this on a fake clock, and fails it if any goroutine is
	// still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		acme := Company{Number: "09446231", Name: "ACME TIMBER LTD", Status: "active"}
		start := time.Now()
		c, err := Lookup(context.Background(), "09446231", []Mirror{
			mirror("mirror-a", acme, 40*time.Millisecond),
			mirror("mirror-b", acme, 15*time.Millisecond),
			mirror("mirror-c", acme, 60*time.Millisecond),
		})
		if c != acme || err != nil {
			t.Errorf("Lookup = %+v, %v; want %+v, nil", c, err, acme)
		}
		if d := time.Since(start); d != 15*time.Millisecond {
			t.Errorf("Lookup returned after %v, want 15ms (the fastest mirror)", d)
		}
	})
}
