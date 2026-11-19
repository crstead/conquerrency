// Package stopall starts workers and stops them all at once.
package stopall

import "sync"

// Start starts n goroutines; goroutine i calls work(i) over and over until
// stopped. The returned stop function, called once, tells every goroutine
// to stop and returns once all of them have returned.
func Start(n int, work func(i int)) (stop func()) {
	done := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					work(i)
				}
			}
		})
	}
	return func() {
		close(done)
		wg.Wait()
	}
}
