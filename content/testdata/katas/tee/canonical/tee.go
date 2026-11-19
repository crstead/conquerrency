// Package tee splits one channel into two.
package tee

// Tee returns two channels that each receive every value from in, in
// order. Both are closed once in is closed or done is closed, whichever
// comes first.
func Tee[T any](done <-chan struct{}, in <-chan T) (<-chan T, <-chan T) {
	out1, out2 := make(chan T), make(chan T)
	go func() {
		defer close(out1)
		defer close(out2)
		for {
			var v T
			var ok bool
			select {
			case v, ok = <-in:
				if !ok {
					return
				}
			case <-done:
				return
			}
			o1, o2 := out1, out2
			for range 2 {
				select {
				case o1 <- v:
					o1 = nil
				case o2 <- v:
					o2 = nil
				case <-done:
					return
				}
			}
		}
	}()
	return out1, out2
}
