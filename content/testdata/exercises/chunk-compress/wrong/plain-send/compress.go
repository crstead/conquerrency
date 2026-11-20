package ship

import "context"

// Waits for each chunk in a select with ctx, but then sends it with a plain
// send: if the caller has stopped receiving, that send blocks forever and
// the channel is never closed.
func Compress(ctx context.Context, chunks [][]byte, ahead int, compress func(context.Context, []byte) []byte) <-chan []byte {
	sem := make(chan struct{}, ahead)
	pending := make(chan chan []byte, ahead)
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
			go func() { done <- compress(ctx, chunk) }()
		}
	}()

	out := make(chan []byte)
	go func() {
		defer close(out)
		for done := range pending {
			select {
			case c := <-done:
				out <- c
				<-sem
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
