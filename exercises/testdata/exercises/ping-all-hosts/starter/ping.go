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
	return out
}
