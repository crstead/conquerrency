package ping

import (
	"sync"
	"time"
)

type Result struct {
	Host string
	RTT  time.Duration
}

// Waits before returning: every pinger blocks on the unbuffered send, since
// nobody can receive until PingAll returns, so wg.Wait never returns.
func PingAll(hosts []string, ping func(host string) time.Duration) <-chan Result {
	out := make(chan Result)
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
