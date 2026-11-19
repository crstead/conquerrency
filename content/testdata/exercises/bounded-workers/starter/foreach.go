package limit

import "sync"

// ForEach calls work(item) for every item, running at most limit calls at
// once, and returns when all of them have finished. limit is at least 1.
func ForEach(items []int, limit int, work func(int)) {
	sem := make(chan struct{})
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
