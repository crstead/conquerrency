// Package pipeline sums the squares of numbers in a three-stage pipeline.
package pipeline

import "context"

// Source returns a channel on which a goroutine it starts sends each of
// nums in order, then closes it. If ctx is done first, it stops and closes
// the channel.
func Source(ctx context.Context, nums []int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Square returns a channel on which a goroutine it starts sends the square
// of each value from in, in order, closing it once in is closed. If ctx
// is done first, it stops and closes the channel.
func Square(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case out <- n * n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// Sum receives from in until it is closed and returns the total. If ctx is
// done first, it returns 0 and ctx.Err().
func Sum(ctx context.Context, in <-chan int) (int, error) {
	total := 0
	for {
		select {
		case n, ok := <-in:
			if !ok {
				return total, nil
			}
			total += n
		case <-ctx.Done():
			return 0, ctx.Err()
		}
	}
}
