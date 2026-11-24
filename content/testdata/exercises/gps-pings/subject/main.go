package main

import (
	"fmt"
	"time"
)

// Ping is one GPS position from a delivery van.
type Ping struct {
	Van      string
	Lat, Lng float64
}

const (
	maxBatch = 50              // pings per request to the dispatch map
	maxWait  = 1 * time.Second // the longest a ping may wait to be sent
)

// forward sends pings to the dispatch map in batches: a batch goes when it
// has maxBatch pings, or when it has waited maxWait, whichever comes
// first. Once pings is closed it sends what's left and returns.
func forward(pings <-chan Ping, send func([]Ping)) {
	var batch []Ping
	for {
		select {
		case p, ok := <-pings:
			if !ok {
				if len(batch) > 0 {
					send(batch)
				}
				return
			}
			batch = append(batch, p)
			if len(batch) == maxBatch {
				send(batch)
				batch = nil
			}
		case <-time.After(maxWait):
			if len(batch) > 0 {
				send(batch)
				batch = nil
			}
		}
	}
}

func run() []string {
	start := time.Now()
	pings := make(chan Ping)
	go func() {
		// Late at night one van is on the road, reporting every 400ms. The
		// gateway shuts down at 6s.
		for range 15 {
			pings <- Ping{"van-12", 51.5072, -0.1276}
			time.Sleep(400 * time.Millisecond)
		}
		close(pings)
	}()
	var log []string
	forward(pings, func(b []Ping) {
		at := time.Since(start).Round(100 * time.Millisecond)
		log = append(log, fmt.Sprintf("sent %d pings at %v", len(b), at))
	})
	return log
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
