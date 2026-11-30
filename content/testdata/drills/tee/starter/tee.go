// Package tee splits one channel into two.
package tee

// Tee returns two channels that each receive every value from in, in
// order. Both are closed once in is closed or done is closed, whichever
// comes first.
func Tee[T any](done <-chan struct{}, in <-chan T) (<-chan T, <-chan T) {
	return nil, nil
}
