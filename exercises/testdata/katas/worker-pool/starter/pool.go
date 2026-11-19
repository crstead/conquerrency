// Package pool runs jobs on a fixed number of workers.
package pool

// Pool starts workers goroutines that receive jobs from jobs and send
// f(job) on the returned channel, which is closed once jobs is closed and
// every result has been sent.
func Pool[J, R any](jobs <-chan J, workers int, f func(J) R) <-chan R {
	return nil
}
