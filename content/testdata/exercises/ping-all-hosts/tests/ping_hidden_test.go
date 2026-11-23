package ping

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// sleepPing takes the given fake time for each host and reports it as the RTT.
func sleepPing(rtt map[string]time.Duration) func(string) time.Duration {
	return func(h string) time.Duration {
		time.Sleep(rtt[h])
		return rtt[h]
	}
}

func TestPingAllStreamsResultsAsTheyFinish(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rtt := map[string]time.Duration{"slow": 3 * time.Second, "fast": time.Second, "mid": 2 * time.Second}
		start := time.Now()
		ch := PingAll([]string{"slow", "fast", "mid"}, sleepPing(rtt))
		if d := time.Since(start); d != 0 {
			t.Fatalf("PingAll took %v to return; it should return at once", d)
		}
		var got []string
		for r := range ch {
			if r.RTT != rtt[r.Host] {
				t.Errorf("%s: RTT = %v, want %v", r.Host, r.RTT, rtt[r.Host])
			}
			if at := time.Since(start); at != rtt[r.Host] {
				t.Errorf("%s: received after %v, want %v (as soon as its ping finished)", r.Host, at, rtt[r.Host])
			}
			got = append(got, r.Host)
		}
		if want := []string{"fast", "mid", "slow"}; !slices.Equal(got, want) {
			t.Errorf("results arrived in order %q, want %q", got, want)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("channel closed after %v, want 3s (when the last ping finished)", d)
		}
	})
}

func TestPingAllManyHosts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rtt := map[string]time.Duration{}
		var hosts []string
		for i := range 50 {
			h := fmt.Sprintf("host%d", i)
			hosts = append(hosts, h)
			rtt[h] = time.Duration(i%5+1) * time.Second
		}
		n := 0
		for range PingAll(hosts, sleepPing(rtt)) {
			n++
		}
		if n != len(hosts) {
			t.Errorf("got %d results for %d hosts, want one per host", n, len(hosts))
		}
	})
}

func TestPingAllNoHosts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if r, ok := <-PingAll(nil, sleepPing(nil)); ok {
			t.Fatalf("received %v with no hosts; the channel should be closed", r)
		}
	})
}
