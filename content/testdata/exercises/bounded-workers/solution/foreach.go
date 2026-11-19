package limit

import "sync"

// ForEach calls work(item) for every item, running at most limit calls at
// once, and returns when all of them have finished. limit is at least 1.
func ForEach(items []int, limit int, work func(int)) {
	// Each buffer slot is a permit: a send completes with no receiver only
	// while the buffer has room, so at most limit goroutines get past the
	// acquire. The rest block there until a running call receives, freeing
	// its slot.
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, it := range items {
		wg.Go(func() {
			sem <- struct{}{}        // acquire a slot
			defer func() { <-sem }() // release it
			work(it)
		})
	}
	wg.Wait()
}
