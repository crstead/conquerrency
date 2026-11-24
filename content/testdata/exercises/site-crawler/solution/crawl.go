package crawl

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"
)

// A Fetcher downloads one page. It honours ctx.
type Fetcher func(ctx context.Context, url string) error

// workers is how many pages may be fetched at once.
const workers = 8

// A Crawler fetches pages for a price-comparison index. Shops' sites ask
// crawlers to leave gap between requests (their robots.txt Crawl-delay),
// so a Crawler keeps track of when it last fetched from each host.
type Crawler struct {
	gap   time.Duration
	fetch Fetcher

	mu   sync.Mutex
	last map[string]time.Time // when the latest request to each host starts (perhaps in the future)
}

// New returns a Crawler that leaves gap between requests to the same host.
func New(gap time.Duration, fetch Fetcher) *Crawler {
	return &Crawler{gap: gap, fetch: fetch, last: map[string]time.Time{}}
}

// Crawl fetches every page with a pool of workers. It returns an error
// wrapping every failed fetch, or one that is ctx.Err() once ctx is done.
// Crawl may be called from several goroutines at once.
func (c *Crawler) Crawl(ctx context.Context, urls []string) error {
	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, u := range urls {
			select {
			case jobs <- u:
			case <-ctx.Done():
				return
			}
		}
	}()

	var mu sync.Mutex
	var errs []error
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for u := range jobs {
				if err := c.get(ctx, u); err != nil && ctx.Err() == nil {
					mu.Lock()
					errs = append(errs, err)
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	return errors.Join(errs...)
}

// get fetches one page once its host's gap has passed.
func (c *Crawler) get(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if err := c.wait(ctx, u.Host); err != nil {
		return err
	}
	if err := c.fetch(ctx, rawURL); err != nil {
		return fmt.Errorf("fetching %s: %w", rawURL, err)
	}
	return nil
}

// wait blocks until a request to host may start, or ctx is done.
func (c *Crawler) wait(ctx context.Context, host string) error {
	// Reserve this request's start time in the same critical section that
	// reads the previous one, so two requests can't both pick the same
	// slot. Then wait outside the lock, so other hosts aren't held up.
	c.mu.Lock()
	at := time.Now()
	if last, ok := c.last[host]; ok {
		at = later(at, last.Add(c.gap))
	}
	c.last[host] = at
	c.mu.Unlock()

	if d := time.Until(at); d > 0 {
		select {
		case <-time.After(d):
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
