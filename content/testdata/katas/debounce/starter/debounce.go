// Package debounce collapses bursts of events.
package debounce

import "time"

// Debounce calls f with the last event of each burst from in, once quiet
// has passed with no new event. When in is closed it calls f at once for
// an event still waiting, then returns.
func Debounce[T any](in <-chan T, quiet time.Duration, f func(T)) {
}
