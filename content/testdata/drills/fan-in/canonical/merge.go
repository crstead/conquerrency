// Package merge fans several channels in to one.
package merge

import "sync"

// Merge returns a channel carrying every value received from any of ins,
// closed once all of ins are closed and drained.
func Merge[T any](ins ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, in := range ins {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
