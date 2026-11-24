package crawl

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestSecondCrawlWaitsForTheGap(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var starts []time.Duration
		start := time.Now()
		fetch := func(ctx context.Context, url string) error {
			mu.Lock()
			starts = append(starts, time.Since(start))
			mu.Unlock()
			return nil
		}
		c := New(time.Second, fetch)
		c.Crawl(context.Background(), []string{"https://shop.example/kettles"})
		c.Crawl(context.Background(), []string{"https://shop.example/toasters"})
		if len(starts) != 2 || starts[0] != 0 || starts[1] != time.Second {
			t.Errorf("two pages on one host, one crawl after the other: fetches started at %v, want [0s 1s]", starts)
		}
	})
}
