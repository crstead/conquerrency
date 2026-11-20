package ship

import "context"

// Compress compresses the chunks of a log file for upload and sends them on
// the returned channel in their original order, each as soon as it and
// every chunk before it are compressed. At most `ahead` chunks are in hand
// at once: a chunk counts from the moment its compression starts until the
// caller has received it. When ctx is done, the channel is closed straight
// away. ahead is at least 1.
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
			// Two waits, each in its own select. In `case out <- <-done`
			// the receive from done is evaluated on entering the select,
			// before the select can see ctx: waiting for a slow chunk would
			// ignore cancellation.
			var c []byte
			select {
			case c = <-done:
			case <-ctx.Done():
				return
			}
			select {
			case out <- c:
				<-sem
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
