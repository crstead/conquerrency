package links

import "sync"

// Status is the HTTP status code one link answered with.
type Status struct {
	URL  string
	Code int
}

// CheckAll checks every url with a pool of `workers` goroutines and sends
// each link's Status on the returned channel as soon as its check finishes.
// The channel is closed after the last Status, so callers can range over
// it. workers is at least 1.
func CheckAll(urls []string, workers int, check func(url string) int) <-chan Status {
	jobs := make(chan string)
	out := make(chan Status)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			// Ends only once jobs is closed and drained.
			for u := range jobs {
				out <- Status{u, check(u)}
			}
		})
	}
	go func() {
		for _, u := range urls {
			jobs <- u
		}
		// The feeder is the only sender on jobs, so it closes it: that's
		// what lets every worker's range end, and so wg.Wait return.
		close(jobs)
	}()
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
