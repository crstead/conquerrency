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

// Gives the whole import a much longer allowance: big imports still get
// cut off, just later, and a real stall takes far too long to notice.
func Import(records <-chan Record, idle time.Duration, save func(Record)) (int, error) {
	n := 0
	stalled := time.After(100 * idle)
	for {
		select {
		case r, ok := <-records:
			if !ok {
				return n, nil
			}
			save(r)
			n++
		case <-stalled:
			return n, ErrStalled
		}
	}
}
