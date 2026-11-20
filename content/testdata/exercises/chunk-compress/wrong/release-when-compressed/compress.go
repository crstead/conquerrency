package ship

import "context"

// Cancellation is handled at both waits, but each chunk gives its slot back
// as soon as it's compressed rather than when the caller receives it: with a
// slow caller, compressed chunks pile up far beyond ahead.
func Compress(ctx context.Context, chunks [][]byte, ahead int, compress func(context.Context, []byte) []byte) <-chan []byte {
	sem := make(chan struct{}, ahead)
	pending := make(chan chan []byte, len(chunks))
	go func() {
		defer close(pending)
		for _, chunk := range chunks {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			done := make(chan []byte, 1)
			pending <- done
			go func() {
				done <- compress(ctx, chunk)
				<-sem
			}()
		}
	}()

	out := make(chan []byte)
	go func() {
		defer close(out)
		for done := range pending {
			var c []byte
			select {
			case c = <-done:
			case <-ctx.Done():
				return
			}
			select {
			case out <- c:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
