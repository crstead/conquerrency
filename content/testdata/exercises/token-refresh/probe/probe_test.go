package main

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// A's refresh finishes at 300ms and clears inflight, which by then is B's
// refresh: C, at 350ms, starts a third one instead of joining B's.
func TestThreeTokens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		got, issued := run()
		want := []string{"A: token-1", "B: token-2", "C: token-3"}
		if !slices.Equal(got, want) || issued != 3 {
			t.Errorf("run() = %q, %d issued; want %q, 3", got, issued, want)
		}
		if d := time.Since(start); d != 650*time.Millisecond {
			t.Errorf("run() took %v, want 650ms", d)
		}
	})
}

// Without the rotation, A's refresh would be shared by B (C comes after it
// has finished, so starts its own).
func TestNoRotation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &tokens{secret: "secret-v1"}
		var a, b string
		done := make(chan struct{})
		go func() {
			a, _ = s.Refresh()
			close(done)
		}()
		time.Sleep(150 * time.Millisecond)
		b, _ = s.Refresh()
		<-done
		if a != "token-1" || b != "token-1" || s.issued != 1 {
			t.Errorf("A at 0, B at 150ms, no rotation: got %q, %q with %d issued; want both token-1, 1 issued", a, b, s.issued)
		}
	})
}
