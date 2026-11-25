package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// A Gate counts the visitors coming through a stadium's turnstiles.
type Gate struct {
	entries int64
}

// Scan is called by a turnstile for each ticket it lets through.
func (g *Gate) Scan() {
	atomic.AddInt64(&g.entries, 1)
}

// TakeCount returns the entries since the last call and starts counting
// again from zero. The stats reporter calls it every few moments.
func (g *Gate) TakeCount() int64 {
	n := g.entries
	g.entries = 0
	return n
}

func run() (reported int64) {
	g := &Gate{}
	stop := make(chan struct{})
	reporterDone := make(chan struct{})
	go func() { // the stats reporter
		defer close(reporterDone)
		for {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Microsecond):
				reported += g.TakeCount()
			}
		}
	}()

	var wg sync.WaitGroup
	for range 8 { // 8 turnstiles, 50,000 visitors each
		wg.Go(func() {
			for range 50_000 {
				g.Scan()
			}
		})
	}
	wg.Wait()
	close(stop)
	<-reporterDone
	reported += g.TakeCount()
	return reported
}

func main() {
	fmt.Printf("visitors counted: %d of 400000\n", run())
}
