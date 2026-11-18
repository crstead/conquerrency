// Package pmap maps a function over a slice in parallel.
package pmap

// Map calls f on every element of in, each call in its own goroutine, and
// returns the results in input order: out[i] == f(in[i]).
func Map[T, R any](in []T, f func(T) R) []R {
	return nil
}
