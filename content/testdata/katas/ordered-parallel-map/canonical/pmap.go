// Package pmap maps a function over a slice on a fixed number of workers.
package pmap

import "sync"

// Map calls f on every element of in, using workers goroutines, and returns
// the results in input order: out[i] == f(in[i]).
func Map[T, R any](in []T, workers int, f func(T) R) []R {
	out := make([]R, len(in))
	idx := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range idx {
				out[i] = f(in[i])
			}
		})
	}
	for i := range in {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return out
}
