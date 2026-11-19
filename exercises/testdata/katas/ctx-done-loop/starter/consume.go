// Package consume handles a stream of values until told to stop.
package consume

import "context"

// Consume calls handle on each value received from in, in order. It
// returns nil once in is closed, or ctx.Err() as soon as ctx is done.
func Consume(ctx context.Context, in <-chan int, handle func(v int)) error {
	return nil
}
