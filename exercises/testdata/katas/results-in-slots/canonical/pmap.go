// Package pmap maps a function over a slice in parallel.
package pmap

import "sync"

// Map calls f on every element of in, each call in its own goroutine, and
// returns the results in input order: out[i] == f(in[i]).
func Map[T, R any](in []T, f func(T) R) []R {
	out := make([]R, len(in))
	var wg sync.WaitGroup
	for i, v := range in {
		wg.Go(func() { out[i] = f(v) })
	}
	wg.Wait()
	return out
}
