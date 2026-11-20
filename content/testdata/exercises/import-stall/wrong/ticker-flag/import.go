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

// Never cuts off a flowing import, but only looks on each tick, so it gives
// up anywhere between idle and twice idle after the last record.
func Import(records <-chan Record, idle time.Duration, save func(Record)) (int, error) {
	n := 0
	tick := time.NewTicker(idle)
	defer tick.Stop()
	seen := false
	for {
		select {
		case r, ok := <-records:
			if !ok {
				return n, nil
			}
			save(r)
			n++
			seen = true
		case <-tick.C:
			if !seen {
				return n, ErrStalled
			}
			seen = false
		}
	}
}
