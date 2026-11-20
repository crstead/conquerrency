package tracking

import (
	"context"
	"time"
)

// The wait watches ctx, but a send nobody receives still blocks forever.
func Watch(ctx context.Context, status func() string, every time.Duration) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		last := ""
		for {
			select {
			case <-time.After(every):
			case <-ctx.Done():
				return
			}
			if s := status(); s != last {
				last = s
				out <- s
			}
		}
	}()
	return out
}
