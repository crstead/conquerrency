package zones

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var ukZones = map[string]int{"SW": 1, "N": 1, "M": 2, "EH": 4, "BT": 5, "ZE": 6}

func TestNewDoesNotLoad(t *testing.T) {
	var loads atomic.Int32
	New(func() map[string]int { loads.Add(1); return ukZones })
	if n := loads.Load(); n != 0 {
		t.Errorf("New read the zone file %d times, want 0: it's read on first use", n)
	}
}

func TestLookups(t *testing.T) {
	z := New(func() map[string]int { return ukZones })
	for pc, want := range map[string]int{
		"SW1A 1AA": 1, "n1 9gu": 1, "M60 2LA": 2, "EH99 1SP": 4,
		"BT1 5GS": 5, " ZE1 0AA": 6, "XX1 1XX": 0,
	} {
		if got := z.Zone(pc); got != want {
			t.Errorf("Zone(%q) = %d, want %d", pc, got, want)
		}
	}
}

// Callers that arrive while the file is being read wait for that read and
// get its table; none reads the file again.
func TestFirstCallsShareOneLoad(t *testing.T) {
	var loads atomic.Int32
	started := make(chan struct{}, 100)
	release := make(chan struct{})
	z := New(func() map[string]int {
		loads.Add(1)
		started <- struct{}{}
		<-release
		return ukZones
	})
	var wg sync.WaitGroup
	for range 40 {
		wg.Go(func() {
			if got := z.Zone("M1 1AE"); got != 2 {
				t.Errorf("Zone(M1 1AE) = %d, want 2", got)
			}
		})
	}
	<-started
	time.Sleep(20 * time.Millisecond) // let the other callers arrive
	close(release)
	wg.Wait()
	for range 50 {
		wg.Go(func() { z.Zone("EH1 1YZ") })
	}
	wg.Wait()
	if n := loads.Load(); n != 1 {
		t.Errorf("zone file read %d times, want 1", n)
	}
}

func TestEmptyZoneFileReadOnce(t *testing.T) {
	var loads atomic.Int32
	z := New(func() map[string]int {
		loads.Add(1)
		return nil // the file had no zones in it
	})
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if got := z.Zone("SW1A 1AA"); got != 0 {
				t.Errorf("Zone with an empty zone file = %d, want 0", got)
			}
		})
	}
	wg.Wait()
	z.Zone("BT1 5GS")
	if n := loads.Load(); n != 1 {
		t.Errorf("empty zone file read %d times, want 1", n)
	}
}

func TestEachZonesLoadsItsOwn(t *testing.T) {
	var loadsA, loadsB atomic.Int32
	a := New(func() map[string]int { loadsA.Add(1); return map[string]int{"SW": 1} })
	b := New(func() map[string]int { loadsB.Add(1); return map[string]int{"SW": 3} })
	if got := a.Zone("SW4 0AA"); got != 1 {
		t.Errorf("a.Zone(SW4 0AA) = %d, want 1", got)
	}
	if got := b.Zone("SW4 0AA"); got != 3 {
		t.Errorf("b.Zone(SW4 0AA) = %d, want 3", got)
	}
	a.Zone("SW4 0AA")
	b.Zone("SW4 0AA")
	if loadsA.Load() != 1 || loadsB.Load() != 1 {
		t.Errorf("zone files read %d and %d times, want 1 each", loadsA.Load(), loadsB.Load())
	}
}
