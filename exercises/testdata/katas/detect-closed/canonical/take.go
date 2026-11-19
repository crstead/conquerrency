// Package take receives a fixed number of values from a channel.
package take

// Take receives up to n values from ch, in order. It returns them and true
// if it got all n, or what it got and false if ch was closed first.
func Take[T any](ch <-chan T, n int) ([]T, bool) {
	got := make([]T, 0, n)
	for range n {
		v, ok := <-ch
		if !ok {
			return got, false
		}
		got = append(got, v)
	}
	return got, true
}
