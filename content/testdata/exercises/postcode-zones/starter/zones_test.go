package zones

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestFirstBurstOfRequests(t *testing.T) {
	var loads atomic.Int32
	z := New(func() map[string]int {
		loads.Add(1)
		time.Sleep(20 * time.Millisecond) // the zone file is large
		return map[string]int{"SW": 1, "EH": 4, "BT": 5}
	})
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if got := z.Zone("EH1 1YZ"); got != 4 {
				t.Errorf("Zone(EH1 1YZ) = %d, want 4", got)
			}
		})
	}
	wg.Wait()
	if n := loads.Load(); n != 1 {
		t.Errorf("zone file read %d times, want 1", n)
	}
}
