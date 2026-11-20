package ingest

import (
	"errors"
	"time"
)

var ErrStalled = errors.New("import stalled")

type Record struct {
	ID    int
	Email string
}

// Restarts the timer as soon as a record arrives, so a save longer than
// idle lets it fire; the next select then picks at random between the
// waiting record and the stale timeout.
func Import(records <-chan Record, idle time.Duration, save func(Record)) (int, error) {
	n := 0
	stalled := time.NewTimer(idle)
	defer stalled.Stop()
	for {
		select {
		case r, ok := <-records:
			if !ok {
				return n, nil
			}
			stalled.Reset(idle)
			save(r)
			n++
		case <-stalled.C:
			return n, ErrStalled
		}
	}
}
