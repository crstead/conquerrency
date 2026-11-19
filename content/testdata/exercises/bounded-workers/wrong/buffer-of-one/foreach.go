package limit

import "sync"

// Returns and never exceeds limit, but runs only one call at a time.
func ForEach(items []int, limit int, work func(int)) {
	sem := make(chan struct{}, 1)
	var wg sync.WaitGroup
	for _, it := range items {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()
			work(it)
		})
	}
	wg.Wait()
}
