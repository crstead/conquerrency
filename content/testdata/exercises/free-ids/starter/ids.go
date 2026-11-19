package ids

// candidates sends lo, lo+1, ..., hi-1 on the returned channel, in order,
// then closes it.
func candidates(lo, hi int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := lo; n < hi; n++ {
			out <- n
		}
	}()
	return out
}

// FirstFree returns the smallest ID in [lo, hi) that isn't in used, or
// false if every ID in the range is taken.
func FirstFree(used map[int]bool, lo, hi int) (int, bool) {
	for id := range candidates(lo, hi) {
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
	var free []int
	for id := range candidates(lo, hi) {
		if !used[id] {
			free = append(free, id)
			if len(free) == n {
				return free
			}
		}
	}
	return free
}
