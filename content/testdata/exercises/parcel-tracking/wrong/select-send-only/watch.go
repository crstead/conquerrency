package tracking

import (
	"context"
	"time"
)

// The send can no longer block forever, but the sleep still can't be
// interrupted: the channel closes up to a whole interval after ctx is done.
func Watch(ctx context.Context, status func() string, every time.Duration) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		last := ""
		for ctx.Err() == nil {
			time.Sleep(every)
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
