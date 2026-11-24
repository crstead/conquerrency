package crawl

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var errNotFound = errors.New("404 not found")

// site is a fake set of shop sites. Each fetch takes delay; pages whose
// path contains "missing" fail. It records when each fetch to each host
// started, from start.
type site struct {
	delay time.Duration
	start time.Time

	mu     sync.Mutex
	starts map[string][]time.Duration
	pages  map[string]int
}

func newSite(delay time.Duration) *site {
	return &site{delay: delay, start: time.Now(), starts: map[string][]time.Duration{}, pages: map[string]int{}}
}

func (s *site) fetch(ctx context.Context, raw string) error {
	u, _ := url.Parse(raw)
	s.mu.Lock()
	s.starts[u.Host] = append(s.starts[u.Host], time.Since(s.start))
	s.pages[raw]++
	s.mu.Unlock()
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if strings.Contains(u.Path, "missing") {
		return errNotFound
	}
	return nil
}

func (s *site) at(host string) []time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	got := slices.Clone(s.starts[host])
	slices.Sort(got)
	return got
}

func pages(host string, n int) []string {
	var us []string
	for i := range n {
		us = append(us, fmt.Sprintf("https://%s/product/%d", host, i))
	}
	return us
}

func seconds(ss ...float64) []time.Duration {
	var ds []time.Duration
	for _, s := range ss {
		ds = append(ds, time.Duration(s*float64(time.Second)))
	}
	return ds
}

func TestOneHostIsSpacedOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		if err := c.Crawl(context.Background(), pages("shop.example", 5)); err != nil {
			t.Fatalf("Crawl = %v, want nil", err)
		}
		if got, want := s.at("shop.example"), seconds(0, 1, 2, 3, 4); !slices.Equal(got, want) {
			t.Errorf("5 pages on one host, gap 1s: fetches started at %v, want %v", got, want)
		}
	})
}

func TestOneHostWithSlowPages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(2500 * time.Millisecond)
		c := New(time.Second, s.fetch)
		if err := c.Crawl(context.Background(), pages("shop.example", 12)); err != nil {
			t.Fatalf("Crawl = %v, want nil", err)
		}
		want := seconds(0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)
		if got := s.at("shop.example"); !slices.Equal(got, want) {
			t.Errorf("12 pages on one host, gap 1s, pages taking 2.5s: fetches started at %v, want %v", got, want)
		}
	})
}

func TestHostsAreSpacedSeparately(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(2*time.Second, s.fetch)
		var urls []string
		a, b := pages("a.example", 3), pages("b.example", 3)
		for i := range 3 {
			urls = append(urls, a[i], b[i])
		}
		start := time.Now()
		if err := c.Crawl(context.Background(), urls); err != nil {
			t.Fatalf("Crawl = %v, want nil", err)
		}
		for _, host := range []string{"a.example", "b.example"} {
			if got, want := s.at(host), seconds(0, 2, 4); !slices.Equal(got, want) {
				t.Errorf("3 pages each on two hosts, gap 2s: fetches to %s started at %v, want %v", host, got, want)
			}
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("Crawl took %v, want 4s", d)
		}
	})
}

func TestAWaitDoesntHoldUpOtherHosts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		var wg sync.WaitGroup
		wg.Go(func() { c.Crawl(context.Background(), pages("a.example", 4)) })
		time.Sleep(500 * time.Millisecond)
		wg.Go(func() { c.Crawl(context.Background(), pages("b.example", 2)) })
		wg.Wait()
		if got, want := s.at("b.example"), seconds(0.5, 1.5); !slices.Equal(got, want) {
			t.Errorf("crawl of b.example started at 0.5s while a.example was waiting: its fetches started at %v, want %v", got, want)
		}
		if got, want := s.at("a.example"), seconds(0, 1, 2, 3); !slices.Equal(got, want) {
			t.Errorf("a.example fetches started at %v, want %v", got, want)
		}
	})
}

func TestGapHoldsAcrossCrawls(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		var wg sync.WaitGroup
		for range 3 {
			wg.Go(func() { c.Crawl(context.Background(), pages("shop.example", 2)) })
		}
		wg.Wait()
		if got, want := s.at("shop.example"), seconds(0, 1, 2, 3, 4, 5); !slices.Equal(got, want) {
			t.Errorf("three crawls at once, 2 pages each on one host: fetches started at %v, want %v", got, want)
		}
	})
}

func TestNoWaitAfterAQuietSpell(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		c.Crawl(context.Background(), pages("shop.example", 1))
		time.Sleep(5 * time.Second)
		c.Crawl(context.Background(), pages("shop.example", 3))
		if got, want := s.at("shop.example"), seconds(0, 5, 6, 7); !slices.Equal(got, want) {
			t.Errorf("one page, 5s quiet, then three: fetches started at %v, want %v", got, want)
		}
	})
}

func TestFailedFetchesAreReported(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		urls := append(pages("shop.example", 2), "https://shop.example/missing/1", "https://other.example/missing/2")
		err := c.Crawl(context.Background(), urls)
		if !errors.Is(err, errNotFound) {
			t.Fatalf("Crawl = %v, want it to wrap the failed fetches", err)
		}
		for _, u := range urls {
			if s.pages[u] != 1 {
				t.Errorf("%s fetched %d times, want 1", u, s.pages[u])
			}
		}
		if got, want := s.at("shop.example"), seconds(0, 1, 2); !slices.Equal(got, want) {
			t.Errorf("fetches to shop.example started at %v, want %v", got, want)
		}
	})
}

func TestCancelWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := newSite(0)
		c := New(time.Second, s.fetch)
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel)
		start := time.Now()
		err := c.Crawl(ctx, pages("shop.example", 5))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Crawl = %v, want context.Canceled", err)
		}
		if d := time.Since(start); d != 1500*time.Millisecond {
			t.Errorf("cancelled at 1.5s, Crawl returned at %v", d)
		}
		time.Sleep(10 * time.Second)
		if got, want := s.at("shop.example"), seconds(0, 1); !slices.Equal(got, want) {
			t.Errorf("fetches started at %v, want %v (none after the cancel)", got, want)
		}
	})
}
