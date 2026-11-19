// Package merge merges two channels in one select loop.
package merge

// Merge returns a channel that receives every value from a and b, as each
// arrives, and is closed once both a and b are closed. A single goroutine
// does the work.
func Merge[T any](a, b <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				out <- v
			}
		}
	}()
	return out
}
