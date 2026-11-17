package ping

import (
	"sync"
	"time"
)

type Result struct {
	Host string
	RTT  time.Duration
}

// Every pinger closes the channel after its send: the first close ends the
// caller's range early, and the other pingers panic, sending on (or closing)
// a closed channel.
func PingAll(hosts []string, ping func(host string) time.Duration) <-chan Result {
	out := make(chan Result)
	var wg sync.WaitGroup
	for _, h := range hosts {
		wg.Go(func() {
			defer close(out)
			out <- Result{h, ping(h)}
		})
	}
	return out
}
