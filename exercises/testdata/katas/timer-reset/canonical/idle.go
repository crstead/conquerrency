// Package idle reads from a channel until it goes quiet.
package idle

import "time"

// ReadUntilIdle receives from in until in is closed or idle passes with
// no value, and returns what it received. timedOut is true if it stopped
// because in went idle.
func ReadUntilIdle[T any](in <-chan T, idle time.Duration) (got []T, timedOut bool) {
	t := time.NewTimer(idle)
	defer t.Stop()
	for {
		select {
		case v, ok := <-in:
			if !ok {
				return got, false
			}
			got = append(got, v)
			t.Reset(idle)
		case <-t.C:
			return got, true
		}
	}
}
