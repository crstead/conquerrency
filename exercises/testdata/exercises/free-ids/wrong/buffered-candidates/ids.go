package ids

// The buffer only delays the block: candidates fills it and then is stuck
// on the next send, as before.
func candidates(lo, hi int) <-chan int {
	out := make(chan int, 64)
	go func() {
		defer close(out)
		for n := lo; n < hi; n++ {
			out <- n
		}
	}()
	return out
}

func FirstFree(used map[int]bool, lo, hi int) (int, bool) {
	for id := range candidates(lo, hi) {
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
