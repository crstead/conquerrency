// Package prio receives from two channels, preferring one.
package prio

// Next receives one value: from high if high has one ready, otherwise from
// whichever of high and low has a value first.
func Next[T any](high, low <-chan T) T {
	select {
	case v := <-high:
		return v
	default:
	}
	select {
	case v := <-high:
		return v
	case v := <-low:
		return v
	}
}
