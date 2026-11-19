// Package merge fans several channels in to one.
package merge

// Merge returns a channel carrying every value received from any of ins,
// closed once all of ins are closed and drained.
func Merge[T any](ins ...<-chan T) <-chan T {
	return nil
}
