// Package runall runs work in parallel and waits for it.
package runall

// RunAll calls work(0), work(1), …, work(n-1), each in its own goroutine,
// and returns once every call has returned.
func RunAll(n int, work func(i int)) {
}
