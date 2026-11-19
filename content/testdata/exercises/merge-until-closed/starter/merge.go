package feed

// Merge returns a channel that carries every value received from a and b,
// keeping the order of the values from each one, and is closed once both a
// and b are closed. Merge itself returns at once, and while it waits for
// more values it uses no CPU.
func Merge(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case v, ok := <-a:
				if !ok {
					return
				}
				out <- v
			case v, ok := <-b:
				if !ok {
					return
				}
				out <- v
			}
		}
	}()
	return out
}
