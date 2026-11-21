package ingest

import (
	"errors"
	"time"
)

// ErrStalled is returned when the sender stops sending without closing the
// channel.
var ErrStalled = errors.New("import stalled")

// Record is one book in a library's catalogue upload.
type Record struct {
	ID   int
	ISBN string
}

// Import saves every record received on records until the channel is
// closed, and returns how many it saved. If Import waits idle for the next
// record and none comes, the uploader has stalled: it gives up and returns
// the count so far with ErrStalled.
func Import(records <-chan Record, idle time.Duration, save func(Record)) (int, error) {
	n := 0
	// One timer, restarted each time Import goes back to waiting. The idle
	// time is per wait, not for the whole import.
	stalled := time.NewTimer(idle)
	defer stalled.Stop()
	for {
		select {
		case r, ok := <-records:
			if !ok {
				return n, nil
			}
			save(r)
			n++
			// Restart only once save is done, so a slow save isn't counted
			// as the uploader stalling. Since Go 1.23, Reset needs no Stop
			// or drain first: no value from before it is received after it.
			stalled.Reset(idle)
		case <-stalled.C:
			return n, ErrStalled
		}
	}
}
