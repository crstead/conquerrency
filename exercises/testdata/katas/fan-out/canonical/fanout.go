// Package fanout spreads jobs from one channel over a fixed set of workers.
package fanout

import "sync"

// Run starts n workers, numbered 0 to n-1, that receive jobs from the one
// jobs channel; worker w calls work(w, job) for each job it receives. Run
// returns once jobs is closed and every job has been handled.
func Run[J any](jobs <-chan J, n int, work func(worker int, job J)) {
	var wg sync.WaitGroup
	for w := range n {
		wg.Go(func() {
			for job := range jobs {
				work(w, job)
			}
		})
	}
	wg.Wait()
}
