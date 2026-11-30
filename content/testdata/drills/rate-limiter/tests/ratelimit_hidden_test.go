package ratelimit

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestWaitSpacesSequentialCalls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(3, time.Second)
		start := time.Now()
		var got []time.Duration
		for range 10 {
			if err := l.Wait(t.Context()); err != nil {
				t.Fatalf("Wait returned %v, want nil", err)
			}
			got = append(got, time.Since(start))
		}
		want := []time.Duration{0, 0, 0, 1e9, 1e9, 1e9, 2e9, 2e9, 2e9, 3e9}
		if !slices.Equal(got, want) {
			t.Errorf("with New(3, 1s), ten calls one after another returned at %v, want %v", got, want)
		}
	})
}

func TestWaitLimitsConcurrentCallers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(3, time.Second)
		start := time.Now()
		var mu sync.Mutex
		var got []time.Duration
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				if err := l.Wait(t.Context()); err != nil {
					t.Errorf("Wait returned %v, want nil", err)
				}
				mu.Lock()
				got = append(got, time.Since(start))
				mu.Unlock()
			})
		}
		wg.Wait()
		slices.Sort(got)
		want := []time.Duration{0, 0, 0, 1e9, 1e9, 1e9, 2e9, 2e9, 2e9, 3e9}
		if !slices.Equal(got, want) {
			t.Errorf("with New(3, 1s), ten callers at once got through at %v, want %v", got, want)
		}
	})
}

func TestTheWindowSlides(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(3, time.Second)
		start := time.Now()
		var got []time.Duration
		wait := func() {
			if err := l.Wait(t.Context()); err != nil {
				t.Fatalf("Wait returned %v, want nil", err)
			}
			got = append(got, time.Since(start))
		}
		wait()
		time.Sleep(500 * time.Millisecond)
		for range 4 {
			wait()
		}
		want := []time.Duration{0, 500e6, 500e6, 1000e6, 1500e6}
		if !slices.Equal(got, want) {
			t.Errorf("with New(3, 1s), one call at 0s then four from 0.5s went through at %v, want %v: at most 3 in any 1s, counted from each call, not reset on the second", got, want)
		}
	})
}

func TestWaitGivesUpWhenCtxIsDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := New(1, time.Second)
		start := time.Now()
		if err := l.Wait(t.Context()); err != nil {
			t.Fatalf("Wait returned %v, want nil", err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		defer cancel()
		err := l.Wait(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Wait with a context that times out at 0.3s returned %v, want context.DeadlineExceeded", err)
		}
		if d := time.Since(start); d != 300*time.Millisecond {
			t.Errorf("Wait with a context that times out at 0.3s returned at %v, want 0.3s", d)
		}
		if err := l.Wait(t.Context()); err != nil {
			t.Fatalf("Wait returned %v, want nil", err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("after a call at 0s and a cancelled one, the next call with New(1, 1s) went through at %v, want 1s: a cancelled call doesn't count", d)
		}
	})
}

func TestManyCallersAtOnce(t *testing.T) {
	l := New(1000, time.Hour)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 10 {
				if err := l.Wait(t.Context()); err != nil {
					t.Errorf("Wait returned %v, want nil", err)
					return
				}
			}
		})
	}
	wg.Wait()
}
