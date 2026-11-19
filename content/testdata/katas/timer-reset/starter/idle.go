// Package idle reads from a channel until it goes quiet.
package idle

import "time"

// ReadUntilIdle receives from in until in is closed or idle passes with
// no value, and returns what it received. timedOut is true if it stopped
// because in went idle.
func ReadUntilIdle[T any](in <-chan T, idle time.Duration) (got []T, timedOut bool) {
	return nil, false
}
