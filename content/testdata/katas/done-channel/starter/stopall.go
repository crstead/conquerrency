// Package stopall starts workers and stops them all at once.
package stopall

// Start starts n goroutines; goroutine i calls work(i) over and over until
// stopped. The returned stop function, called once, tells every goroutine
// to stop and returns once all of them have returned.
func Start(n int, work func(i int)) (stop func()) {
	return func() {}
}
