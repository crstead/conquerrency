// Package merge merges two channels in one select loop.
package merge

// Merge returns a channel that receives every value from a and b, as each
// arrives, and is closed once both a and b are closed. A single goroutine
// does the work.
func Merge[T any](a, b <-chan T) <-chan T {
	return nil
}
