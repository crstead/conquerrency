package ids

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

// Draining lets candidates finish, but only after it has sent every ID in
// the range, which for a large range takes practically forever.
func FirstFree(used map[int]bool, lo, hi int) (int, bool) {
	ch := candidates(lo, hi)
	defer func() {
		for range ch {
		}
	}()
	for id := range ch {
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
	ch := candidates(lo, hi)
	defer func() {
		for range ch {
		}
	}()
	var free []int
	for id := range ch {
		if !used[id] {
			free = append(free, id)
			if len(free) == n {
				return free
			}
		}
	}
	return free
}
