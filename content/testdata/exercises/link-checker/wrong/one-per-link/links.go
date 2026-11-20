package links

import "sync"

type Status struct {
	URL  string
	Code int
}

// Drops the pool: one goroutine per link, so every check runs at once,
// however many workers were asked for.
func CheckAll(urls []string, workers int, check func(url string) int) <-chan Status {
	out := make(chan Status)
	var wg sync.WaitGroup
	for _, u := range urls {
		wg.Go(func() {
			out <- Status{u, check(u)}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
