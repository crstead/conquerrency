package main

import (
	"fmt"
	"math"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Position struct{ Lat, Lon float64 }

// A Tracker holds a hire scooter's last known position. The scooter's GPS
// feed updates it, and the map in the customers' app reads it.
type Tracker struct {
	seq atomic.Uint64 // odd while an update is in progress
	pos Position
}

func (t *Tracker) Update(p Position) {
	t.seq.Add(1) // odd: an update is in progress
	t.pos = p
	t.seq.Add(1) // even again: the update is complete
}

// Read returns the position, never one that an update was halfway through
// writing: if an update overlapped the read, it reads again.
func (t *Tracker) Read() Position {
	for {
		before := t.seq.Load()
		if before%2 == 1 {
			runtime.Gosched() // an update is in progress
			continue
		}
		p := t.pos
		if t.seq.Load() == before {
			return p
		}
	}
}

// The scooter rides a straight road: step i of the ride is at route(i).
func route(i int) Position {
	return Position{Lat: 51.5 + float64(i)/1e5, Lon: -0.1 - float64(i)/1e5}
}

func onRoute(p Position) bool {
	return p == route(int(math.Round((p.Lat-51.5)*1e5)))
}

func run() (shown, offRoute int) {
	t := &Tracker{}
	t.Update(route(0))
	var wg sync.WaitGroup
	wg.Go(func() { // the GPS feed
		for i := 1; i <= 200; i++ {
			t.Update(route(i))
			time.Sleep(10 * time.Microsecond)
		}
	})
	wg.Go(func() { // the map
		for range 200 {
			if !onRoute(t.Read()) {
				offRoute++
			}
			shown++
			time.Sleep(10 * time.Microsecond)
		}
	})
	wg.Wait()
	return shown, offRoute
}

func main() {
	shown, offRoute := run()
	fmt.Printf("positions shown: %d, off the road: %d\n", shown, offRoute)
}
