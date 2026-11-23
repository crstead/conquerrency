package dns

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func addrOf(host string) string { return "10.0.0." + fmt.Sprint(len(host)) }

func TestFirstLookup(t *testing.T) {
	r := NewResolver(func(host string) (string, error) { return addrOf(host), nil })
	if addr, err := r.Resolve("golang.org"); err != nil || addr != addrOf("golang.org") {
		t.Fatalf("Resolve(golang.org) = %q, %v; want %q, nil", addr, err, addrOf("golang.org"))
	}
}

// While upstream is slow to answer for one host, hosts already cached are
// still answered at once.
func TestCachedHostsDuringSlowLookup(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	r := NewResolver(func(host string) (string, error) {
		if host == "slow.example" {
			close(started)
			<-release
		}
		return addrOf(host), nil
	})
	if _, err := r.Resolve("fast.example"); err != nil {
		t.Fatalf("first Resolve(fast.example) = %v, want nil", err)
	}

	slowDone := make(chan struct{})
	go func() {
		defer close(slowDone)
		r.Resolve("slow.example")
	}()
	<-started

	fastDone := make(chan string)
	go func() {
		addr, _ := r.Resolve("fast.example")
		fastDone <- addr
	}()
	select {
	case addr := <-fastDone:
		if addr != addrOf("fast.example") {
			t.Errorf("Resolve(fast.example) from the cache = %q, want %q", addr, addrOf("fast.example"))
		}
		close(release)
	case <-time.After(time.Second):
		t.Error("Resolve of a cached host waited for another host's upstream lookup")
		close(release)
		<-fastDone
	}
	<-slowDone
}

func TestErrorsAreNotCached(t *testing.T) {
	fail := true
	r := NewResolver(func(host string) (string, error) {
		if fail {
			return "", errors.New("SERVFAIL")
		}
		return addrOf(host), nil
	})
	if _, err := r.Resolve("flaky.example"); err == nil {
		t.Fatal("first Resolve: got no error, want upstream's")
	}
	fail = false
	if addr, err := r.Resolve("flaky.example"); err != nil || addr != addrOf("flaky.example") {
		t.Errorf("after upstream recovered: got %q, %v; want the address", addr, err)
	}
}

// A crawler starting up: many goroutines resolving a handful of hosts, all
// at once and mostly uncached.
func TestManyGoroutines(t *testing.T) {
	var asked atomic.Int64
	r := NewResolver(func(host string) (string, error) {
		asked.Add(1)
		time.Sleep(time.Millisecond)
		return addrOf(host), nil
	})
	hosts := []string{"a.io", "bb.io", "ccc.io", "dddd.io", "eeeee.io", "ffffff.io"}
	var wg sync.WaitGroup
	for g := range 30 {
		wg.Go(func() {
			for i := range 20 {
				h := hosts[(g+i)%len(hosts)]
				if addr, err := r.Resolve(h); err != nil || addr != addrOf(h) {
					t.Errorf("Resolve(%s) = %q, %v; want %q, nil", h, addr, err, addrOf(h))
					return
				}
			}
		})
	}
	wg.Wait()
	before := asked.Load()
	for _, h := range hosts {
		r.Resolve(h)
	}
	if asked.Load() != before {
		t.Errorf("resolving %d hosts already resolved asked upstream %d more times, want 0", len(hosts), asked.Load()-before)
	}
}
