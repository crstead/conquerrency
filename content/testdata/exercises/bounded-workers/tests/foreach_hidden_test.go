package limit

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// measure runs ForEach over n items, each call taking one second of fake
// time, and returns the most calls seen running at once and the elapsed time.
func measure(t *testing.T, n, limit int) (maxInFlight int, elapsed time.Duration) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		inFlight := 0
		start := time.Now()
		ForEach(make([]int, n), limit, func(int) {
			mu.Lock()
			inFlight++
			maxInFlight = max(maxInFlight, inFlight)
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			inFlight--
			mu.Unlock()
		})
		elapsed = time.Since(start)
	})
	return maxInFlight, elapsed
}

func TestForEachNeverExceedsLimit(t *testing.T) {
	for _, limit := range []int{1, 2, 3} {
		if got, _ := measure(t, 10, limit); got > limit {
			t.Errorf("limit %d: %d calls ran at once, want at most %d", limit, got, limit)
		}
	}
}

func TestForEachUsesTheWholeLimit(t *testing.T) {
	got, elapsed := measure(t, 10, 3)
	if got != 3 {
		t.Errorf("limit 3: at most %d calls ran at once, want 3", got)
	}
	// 10 one-second calls, 3 at a time, take 4 seconds.
	if elapsed != 4*time.Second {
		t.Errorf("limit 3: 10 one-second calls took %v, want 4s", elapsed)
	}
}

func TestForEachLimitAboveItems(t *testing.T) {
	if got, elapsed := measure(t, 2, 5); got != 2 || elapsed != time.Second {
		t.Errorf("2 items, limit 5: %d at once in %v, want 2 at once in 1s", got, elapsed)
	}
}

func TestForEachNoItems(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ForEach(nil, 2, func(int) { t.Error("work called with no items") })
	})
}
