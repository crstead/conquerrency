// Package try sends and receives without blocking.
package try

// TrySend sends v on ch if that can happen right now, without blocking,
// and reports whether it did. Otherwise v is dropped.
func TrySend[T any](ch chan<- T, v T) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}

// TryRecv receives a value from ch if one can be had right now, without
// blocking. ok reports whether it got one.
func TryRecv[T any](ch <-chan T) (v T, ok bool) {
	select {
	case v = <-ch:
		return v, true
	default:
		return v, false
	}
}
