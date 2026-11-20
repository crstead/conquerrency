package links

import "sync"

type Status struct {
	URL  string
	Code int
}

// Closes jobs, but waits for the workers before returning: they block on
// the unbuffered out, since the caller can't receive until CheckAll returns.
func CheckAll(urls []string, workers int, check func(url string) int) <-chan Status {
	jobs := make(chan string)
	out := make(chan Status)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for u := range jobs {
				out <- Status{u, check(u)}
			}
		})
	}
	go func() {
		for _, u := range urls {
			jobs <- u
		}
		close(jobs)
	}()
	wg.Wait()
	close(out)
	return out
}
