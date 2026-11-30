// Package pmap maps a function over a slice on a fixed number of workers.
package pmap

// Map calls f on every element of in, using workers goroutines, and returns
// the results in input order: out[i] == f(in[i]).
func Map[T, R any](in []T, workers int, f func(T) R) []R {
	return nil
}
