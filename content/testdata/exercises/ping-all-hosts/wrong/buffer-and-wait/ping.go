package ping

import (
	"sync"
	"time"
)

type Result struct {
	Host string
	RTT  time.Duration
}

// No send blocks and the channel is closed once, but PingAll only returns
// after the slowest ping, so no result arrives as soon as it's ready.
func PingAll(hosts []string, ping func(host string) time.Duration) <-chan Result {
	out := make(chan Result, len(hosts))
	var wg sync.WaitGroup
	for _, h := range hosts {
		wg.Go(func() {
			out <- Result{h, ping(h)}
		})
	}
	wg.Wait()
	close(out)
	return out
}
