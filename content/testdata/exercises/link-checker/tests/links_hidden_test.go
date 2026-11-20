package links

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// checker checks links in one second of fake time each, answering 404 for
// links ending in "/old", and records how many checks ran at once.
type checker struct {
	mu       sync.Mutex
	inFlight int
	most     int
	calls    int
}

func (c *checker) check(url string) int {
	c.mu.Lock()
	c.inFlight++
	c.calls++
	c.most = max(c.most, c.inFlight)
	c.mu.Unlock()

	time.Sleep(time.Second)

	c.mu.Lock()
	c.inFlight--
	c.mu.Unlock()
	return codeFor(url)
}

// codeFor is the status a link answers with: 404 for links ending in "/old".
func codeFor(url string) int {
	if strings.HasSuffix(url, "/old") {
		return 404
	}
	return 200
}

func urlsN(n int) []string {
	var urls []string
	for i := range n {
		u := fmt.Sprintf("/page%02d", i)
		if i%4 == 3 {
			u += "/old"
		}
		urls = append(urls, u)
	}
	return urls
}

// Links are handed out in order and every check takes a second, so with 3
// workers links 0-2 finish after 1s, 3-5 after 2s, and so on.
func TestCheckAllStreamsWithAFixedPool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &checker{}
		urls := urlsN(10)
		index := map[string]int{}
		for i, u := range urls {
			index[u] = i
		}
		start := time.Now()
		ch := CheckAll(urls, 3, c.check)
		if d := time.Since(start); d != 0 {
			t.Fatalf("CheckAll took %v to return; it should return at once", d)
		}
		var got []string
		for s := range ch {
			i := index[s.URL]
			if want := time.Duration(i/3+1) * time.Second; time.Since(start) != want {
				t.Errorf("%s received after %v, want %v (as soon as its check finished)", s.URL, time.Since(start), want)
			}
			if want := codeFor(s.URL); s.Code != want {
				t.Errorf("%s: code %d, want %d", s.URL, s.Code, want)
			}
			got = append(got, s.URL)
		}
		slices.Sort(got)
		if !slices.Equal(got, urls) {
			t.Errorf("got statuses for %q, want %q", got, urls)
		}
		if c.most != 3 {
			t.Errorf("at most %d checks ran at once, want exactly 3", c.most)
		}
		if c.calls != 10 {
			t.Errorf("check called %d times, want 10", c.calls)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("channel closed after %v, want 4s (when the last check finished)", d)
		}
	})
}

func TestCheckAllNeverExceedsWorkers(t *testing.T) {
	for _, workers := range []int{1, 2, 5} {
		synctest.Test(t, func(t *testing.T) {
			c := &checker{}
			n := 0
			for range CheckAll(urlsN(23), workers, c.check) {
				n++
			}
			if n != 23 {
				t.Errorf("workers %d: got %d statuses, want 23", workers, n)
			}
			if c.most != workers {
				t.Errorf("workers %d: at most %d checks ran at once, want %d", workers, c.most, workers)
			}
		})
	}
}

func TestCheckAllMoreWorkersThanLinks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &checker{}
		start := time.Now()
		n := 0
		for range CheckAll(urlsN(2), 8, c.check) {
			n++
		}
		if n != 2 || time.Since(start) != time.Second {
			t.Errorf("2 links, 8 workers: %d statuses after %v, want 2 after 1s", n, time.Since(start))
		}
	})
}

func TestCheckAllNoLinks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &checker{}
		if s, ok := <-CheckAll(nil, 3, c.check); ok {
			t.Fatalf("received %v with no links; the channel should be closed", s)
		}
	})
}
