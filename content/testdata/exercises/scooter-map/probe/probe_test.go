package main

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"
)

// Read's plain read of pos races with Update's plain write, whatever seq
// says.
func TestRunRaces(t *testing.T) {
	shown, offRoute := run()
	t.Logf("positions shown: %d, off the road: %d", shown, offRoute)
}

// The colleague's version: Lat and Lon in two atomics, no seq.
type twoAtomics struct{ lat, lon atomic.Uint64 }

func (a *twoAtomics) Update(p Position) {
	a.lat.Store(math.Float64bits(p.Lat))
	a.lon.Store(math.Float64bits(p.Lon))
}

func (a *twoAtomics) Read() Position {
	return Position{math.Float64frombits(a.lat.Load()), math.Float64frombits(a.lon.Load())}
}

// Race-free, but a Read between the two stores of an Update gets the new
// Lat with the old Lon: a position off the road.
func TestTwoAtomicsTear(t *testing.T) {
	a := &twoAtomics{}
	a.Update(route(0))
	a.lat.Store(math.Float64bits(route(500).Lat)) // Update(route(500)) has stored Lat...
	p := a.Read()                                 // ...the map reads...
	a.lon.Store(math.Float64bits(route(500).Lon)) // ...and then Lon is stored
	if onRoute(p) {
		t.Fatalf("Read in the middle of an Update = %v, which is on the road", p)
	}
	if p != (Position{route(500).Lat, route(0).Lon}) {
		t.Fatalf("Read = %v, want the new Lat with the old Lon", p)
	}
}

// The fix: an atomic pointer to a Position that is never changed once
// stored. Race-free, and every position read is one that was written.
func TestPointerNeverTears(t *testing.T) {
	var pos atomic.Pointer[Position]
	p0 := route(0)
	pos.Store(&p0)
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := 1; i <= 2000; i++ {
			p := route(i)
			pos.Store(&p)
		}
	})
	wg.Go(func() {
		for range 2000 {
			if p := *pos.Load(); !onRoute(p) {
				t.Errorf("read %v, off the road", p)
				return
			}
		}
	})
	wg.Wait()
}
