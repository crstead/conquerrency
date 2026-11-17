package ids

import "context"

// candidates sends lo, lo+1, ..., hi-1 on the returned channel, in order,
// then closes it. It stops early, and closes the channel, once ctx is done.
func candidates(ctx context.Context, lo, hi int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := lo; n < hi; n++ {
			// Wait for a receiver or for the caller to give up, whichever
			// comes first, so an abandoned send can't block forever.
			select {
			case out <- n:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

// FirstFree returns the smallest ID in [lo, hi) that isn't in used, or
// false if every ID in the range is taken.
func FirstFree(used map[int]bool, lo, hi int) (int, bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // however we return, tell candidates to stop
	for id := range candidates(ctx, lo, hi) {
		if !used[id] {
			return id, true
		}
	}
	return 0, false
}

// Free returns the n smallest IDs in [lo, hi) that aren't in used, in order,
// or fewer if the range runs out first.
func Free(used map[int]bool, lo, hi, n int) []int {
	if n <= 0 {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var free []int
	for id := range candidates(ctx, lo, hi) {
		if !used[id] {
			free = append(free, id)
			if len(free) == n {
				return free
			}
		}
	}
	return free
}
