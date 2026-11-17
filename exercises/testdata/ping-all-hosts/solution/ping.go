package ping

import (
	"sync"
	"time"
)

// Result is the round-trip time to one host.
type Result struct {
	Host string
	RTT  time.Duration
}

// PingAll pings every host at the same time and sends each host's Result on
// the returned channel as soon as its ping finishes. The channel is closed
// after the last Result, so callers can range over it.
func PingAll(hosts []string, ping func(host string) time.Duration) <-chan Result {
	out := make(chan Result)
	var wg sync.WaitGroup
	for _, h := range hosts {
		wg.Go(func() {
			out <- Result{h, ping(h)}
		})
	}
	// Close exactly once, after the last send. The waiting happens in its
	// own goroutine: the pingers can only finish while the caller receives,
	// and the caller can only receive once PingAll has returned.
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
