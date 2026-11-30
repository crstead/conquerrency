// Package pool runs jobs on a fixed number of workers.
package pool

import "sync"

// Pool starts workers goroutines that receive jobs from jobs and send
// f(job) on the returned channel, which is closed once jobs is closed and
// every result has been sent.
func Pool[J, R any](jobs <-chan J, workers int, f func(J) R) <-chan R {
	results := make(chan R)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range jobs {
				results <- f(job)
			}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
