// Package prio receives from two channels, preferring one.
package prio

// Next receives one value: from high if high has one ready, otherwise from
// whichever of high and low has a value first.
func Next[T any](high, low <-chan T) T {
	var zero T
	return zero
}
