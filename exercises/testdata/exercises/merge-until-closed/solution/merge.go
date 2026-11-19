package feed

// Merge returns a channel that carries every value received from a and b,
// keeping the order of the values from each one, and is closed once both a
// and b are closed. Merge itself returns at once, and while it waits for
// more values it uses no CPU.
func Merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		// A receive from a nil channel blocks forever, so a select never
		// chooses a nil channel's case. Setting a closed input to nil turns
		// its case off; without that, a closed channel is always ready and
		// the select would pick it again and again.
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
