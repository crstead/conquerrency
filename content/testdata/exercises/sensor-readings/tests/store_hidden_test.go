package telemetry

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type written struct {
	at    time.Duration
	batch []Reading
}

// sensor sends n readings named name-0, name-1, ..., one every gap, then
// closes its channel at closeAt.
func sensor(name string, n int, gap, closeAt time.Duration) <-chan Reading {
	start := time.Now()
	ch := make(chan Reading)
	go func() {
		for i := range n {
			time.Sleep(time.Duration(i)*gap - time.Since(start))
			ch <- Reading{fmt.Sprintf("%s-%d", name, i), -18}
		}
		time.Sleep(closeAt - time.Since(start))
		close(ch)
	}()
	return ch
}

// run calls Run with maxWait = 5s and returns the writes and when Run
// returned.
func run(t *testing.T, sensors []<-chan Reading, size int) ([]written, time.Duration) {
	t.Helper()
	start := time.Now()
	var mu sync.Mutex
	var ws []written
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(sensors, size, 5*time.Second, func(b []Reading) {
			mu.Lock()
			defer mu.Unlock()
			ws = append(ws, written{time.Since(start), slices.Clone(b)})
		})
	}()
	select {
	case <-done:
	case <-time.After(24 * time.Hour):
		t.Fatal("Run still hadn't returned a day after every sensor closed")
	}
	mu.Lock()
	defer mu.Unlock()
	return ws, time.Since(start)
}

func sizes(ws []written) []int {
	var out []int
	for _, w := range ws {
		out = append(out, len(w.batch))
	}
	return out
}

func times(ws []written) []time.Duration {
	var out []time.Duration
	for _, w := range ws {
		out = append(out, w.at)
	}
	return out
}

// everyReadingOnce checks every reading the sensors sent was written
// exactly once.
func everyReadingOnce(t *testing.T, ws []written, sent map[string]int) {
	t.Helper()
	seen := map[string]int{}
	for _, w := range ws {
		for _, r := range w.batch {
			seen[r.Sensor]++
		}
	}
	for name, n := range sent {
		for i := range n {
			id := fmt.Sprintf("%s-%d", name, i)
			if seen[id] != 1 {
				t.Errorf("reading %s was written %d times, want once", id, seen[id])
			}
		}
	}
}

func TestTailAtEndOfShift(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{
			sensor("f1", 3, 0, time.Second),
			sensor("f2", 4, 0, time.Second),
		}, 10)
		if !slices.Equal(sizes(ws), []int{7}) || !slices.Equal(times(ws), []time.Duration{time.Second}) {
			t.Errorf("7 readings, sensors closed at 1s, batches of 10, maxWait 5s: wrote batches of %v at %v; want one of 7 at 1s", sizes(ws), times(ws))
		}
		if returned != time.Second {
			t.Errorf("Run returned at %v, want 1s, when the sensors closed", returned)
		}
		everyReadingOnce(t, ws, map[string]int{"f1": 3, "f2": 4})
	})
}

func TestTailAfterFullBatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{
			sensor("f1", 12, 0, 2*time.Second),
			sensor("f2", 13, 0, 3*time.Second),
		}, 10)
		if !slices.Equal(sizes(ws), []int{10, 10, 5}) || !slices.Equal(times(ws), []time.Duration{0, 0, 3 * time.Second}) {
			t.Errorf("25 readings at 0s, sensors closed at 2s and 3s, batches of 10: wrote batches of %v at %v; want 10 and 10 at 0s, then 5 at 3s", sizes(ws), times(ws))
		}
		if returned != 3*time.Second {
			t.Errorf("Run returned at %v, want 3s, when the last sensor closed", returned)
		}
		everyReadingOnce(t, ws, map[string]int{"f1": 12, "f2": 13})
	})
}

func TestNothingLeft(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{sensor("f1", 20, 0, time.Second)}, 10)
		if !slices.Equal(sizes(ws), []int{10, 10}) {
			t.Errorf("20 readings, batches of 10, closed at 1s: wrote batches of %v, want [10 10] and no empty one", sizes(ws))
		}
		if returned != time.Second {
			t.Errorf("Run returned at %v, want 1s", returned)
		}
	})
}

func TestNoReadings(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{sensor("f1", 0, 0, 0), sensor("f2", 0, 0, time.Second)}, 10)
		if len(ws) > 0 || returned != time.Second {
			t.Errorf("no readings, sensors closed at 0s and 1s: wrote batches of %v and returned at %v; want no writes, returned at 1s", sizes(ws), returned)
		}
	})
}

func TestMaxWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{sensor("f1", 3, 3*time.Second, 20*time.Second)}, 10)
		want := []time.Duration{5 * time.Second, 11 * time.Second}
		if !slices.Equal(sizes(ws), []int{2, 1}) || !slices.Equal(times(ws), want) {
			t.Errorf("readings at 0s, 3s, 6s, closed at 20s, maxWait 5s: wrote batches of %v at %v; want 2 at 5s and 1 at 11s", sizes(ws), times(ws))
		}
		if returned != 20*time.Second {
			t.Errorf("Run returned at %v, want 20s", returned)
		}
	})
}

// The last reading comes just before the end of the shift.
func TestTailWrittenAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ws, returned := run(t, []<-chan Reading{sensor("f1", 2, time.Second, 1500*time.Millisecond)}, 10)
		if !slices.Equal(sizes(ws), []int{2}) || !slices.Equal(times(ws), []time.Duration{1500 * time.Millisecond}) {
			t.Errorf("readings at 0s and 1s, closed at 1.5s, maxWait 5s: wrote batches of %v at %v; want 2 at 1.5s, when the sensor closed", sizes(ws), times(ws))
		}
		if returned != 1500*time.Millisecond {
			t.Errorf("Run returned at %v, want 1.5s", returned)
		}
	})
}
