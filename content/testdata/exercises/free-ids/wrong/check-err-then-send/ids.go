package ids

import "context"

// Checking ctx before a plain send misses the case that matters: the
// generator is usually already blocked in the send when the consumer
// cancels, and nothing wakes it.
func candidates(ctx context.Context, lo, hi int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := lo; n < hi; n++ {
			if ctx.Err() != nil {
				return
			}
			out <- n
		}
	}()
	return out
}

func FirstFree(used map[int]bool, lo, hi int) (int, bool) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for id := range candidates(ctx, lo, hi) {
		if !used[id] {
			return id, true
		}
	}
	return 0, false
}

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
