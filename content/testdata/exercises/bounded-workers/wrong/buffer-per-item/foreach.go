package limit

import "sync"

// Never blocks, but nothing limits how many calls run at once.
func ForEach(items []int, limit int, work func(int)) {
	sem := make(chan struct{}, len(items))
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
