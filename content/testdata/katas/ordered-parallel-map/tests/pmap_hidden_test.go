package pmap

import (
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestMapKeepsInputOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Durations chosen so the calls finish in a different order from
		// the input.
		in := []int{5, 1, 4, 2, 3, 1}
		got := Map(in, 2, func(n int) string {
			time.Sleep(time.Duration(n) * time.Second)
			return fmt.Sprint(n * n)
		})
		if want := []string{"25", "1", "16", "4", "9", "1"}; !slices.Equal(got, want) {
			t.Errorf("Map = %q, want %q (in input order)", got, want)
		}
	})
}

func TestMapRunsOnTheGivenNumberOfWorkers(t *testing.T) {
	for _, c := range []struct {
		items, workers int
		want           time.Duration
	}{
		{10, 3, 4 * time.Second},
		{10, 1, 10 * time.Second},
		{2, 5, time.Second},
	} {
		name := fmt.Sprintf("%d items on %d workers", c.items, c.workers)
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var running, most atomic.Int32
				start := time.Now()
				Map(make([]int, c.items), c.workers, func(int) int {
					n := running.Add(1)
					for {
						m := most.Load()
						if n <= m || most.CompareAndSwap(m, n) {
							break
						}
					}
					time.Sleep(time.Second)
					running.Add(-1)
					return 0
				})
				if want := min(c.items, c.workers); most.Load() != int32(want) {
					t.Errorf("%d items on %d workers: %d calls of f ran at once, want %d", c.items, c.workers, most.Load(), want)
				}
				if d := time.Since(start); d != c.want {
					t.Errorf("%d one-second calls on %d workers took %v, want %v", c.items, c.workers, d, c.want)
				}
			})
		})
	}
}

func TestMapCallsEachElementOnce(t *testing.T) {
	in := make([]int, 200)
	for i := range in {
		in[i] = i
	}
	var calls atomic.Int32
	got := Map(in, 4, func(n int) int { calls.Add(1); return n + 1 })
	if c := calls.Load(); c != int32(len(in)) {
		t.Errorf("f was called %d times, want %d", c, len(in))
	}
	if len(got) != len(in) {
		t.Fatalf("len(Map) = %d, want %d", len(got), len(in))
	}
	for i, v := range got {
		if v != i+1 {
			t.Fatalf("out[%d] = %d, want %d", i, v, i+1)
		}
	}
}

func TestMapEmpty(t *testing.T) {
	got := Map([]string{}, 3, func(s string) int { t.Errorf("f(%q) called on empty input", s); return 0 })
	if got == nil || len(got) != 0 {
		t.Errorf("Map of an empty slice = %#v, want an empty, non-nil slice", got)
	}
}
