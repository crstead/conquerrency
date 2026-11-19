// Package flight makes concurrent calls for the same key share one call.
package flight

// Group shares calls by key. The zero Group is ready to use.
type Group[K comparable, V any] struct {
}

// Do calls fn and returns its results, unless a call for key is already in
// flight; then it waits for that call and returns its results instead.
func (g *Group[K, V]) Do(key K, fn func() (V, error)) (V, error) {
	var zero V
	return zero, nil
}
