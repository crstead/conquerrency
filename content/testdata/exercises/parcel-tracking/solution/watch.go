package tracking

import (
	"context"
	"time"
)

// Watch polls status every interval, the first time one interval after it
// is called, and sends each status that differs from the previous one on the
// returned channel. Once ctx is done it stops and closes the channel
// straight away, whether or not anyone is still reading it.
func Watch(ctx context.Context, status func() string, every time.Duration) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		last := ""
		for {
			// Both blocking steps, the wait and the send, also watch ctx:
			// checking ctx.Err() between them can't interrupt either.
			select {
			case <-time.After(every):
			case <-ctx.Done():
				return
			}
			if s := status(); s != last {
				last = s
				select {
				case out <- s:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}
