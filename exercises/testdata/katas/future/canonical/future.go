// Package future runs a function in the background and hands back its
// result later.
package future

// Result is what f returned.
type Result[T any] struct {
	Val T
	Err error
}

// Start runs f in a goroutine of its own and returns at once. The
// returned channel, buffered so the goroutine never blocks, delivers f's
// one Result when f returns.
func Start[T any](f func() (T, error)) <-chan Result[T] {
	ch := make(chan Result[T], 1)
	go func() {
		v, err := f()
		ch <- Result[T]{v, err}
	}()
	return ch
}
