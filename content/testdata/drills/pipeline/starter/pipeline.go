// Package pipeline sums the squares of numbers in a three-stage pipeline.
package pipeline

import "context"

// Source returns a channel on which a goroutine it starts sends each of
// nums in order, then closes it. If ctx is done first, it stops and closes
// the channel.
func Source(ctx context.Context, nums []int) <-chan int {
	return nil
}

// Square returns a channel on which a goroutine it starts sends the square
// of each value from in, in order, closing it once in is closed. If ctx
// is done first, it stops and closes the channel.
func Square(ctx context.Context, in <-chan int) <-chan int {
	return nil
}

// Sum receives from in until it is closed and returns the total. If ctx is
// done first, it returns 0 and ctx.Err().
func Sum(ctx context.Context, in <-chan int) (int, error) {
	return 0, nil
}
