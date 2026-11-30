// Package send sends on channels without getting stranded.
package send

import "context"

// Send sends v on ch, waiting for a receiver or room in the buffer, unless
// ctx is done first; then it returns ctx.Err() without sending.
func Send[T any](ctx context.Context, ch chan<- T, v T) error {
	return nil
}

// Produce sends 0, 1, ..., n-1 on out with Send, stopping at the first send
// that fails and returning its error. It closes out before returning.
func Produce(ctx context.Context, out chan<- int, n int) error {
	return nil
}
