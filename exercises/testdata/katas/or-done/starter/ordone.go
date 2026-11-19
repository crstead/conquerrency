// Package ordone reads a channel until it closes or done closes.
package ordone

// OrDone returns a channel that receives each value from c, in order, and
// is closed once c is closed or done is closed, whichever comes first.
func OrDone[T any](done <-chan struct{}, c <-chan T) <-chan T {
	return nil
}
