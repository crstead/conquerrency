package main

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

var errUnavailable = errors.New("fares: 503 service unavailable")

// fareAPI is the airline's fare API. Each call takes 50ms. It's down for a
// deploy until upAt. It records the calls made to it.
type fareAPI struct {
	start time.Time
	upAt  time.Duration

	mu      sync.Mutex
	calls   []time.Duration // when each call was made
	byRoute map[string]int  // calls for each route
}

func (a *fareAPI) fares(ctx context.Context, route string) ([]int, error) {
	a.mu.Lock()
	a.calls = append(a.calls, time.Since(a.start))
	a.byRoute[route]++
	a.mu.Unlock()
	time.Sleep(50 * time.Millisecond)
	if time.Since(a.start) < a.upAt {
		return nil, errUnavailable
	}
	return []int{129, 149, 189}, nil
}

// retry calls op up to tries times, waiting wait before the second try
// and twice the wait before each one after, and returns the last error.
func retry(ctx context.Context, tries int, wait time.Duration, op func() error) error {
	var err error
	for try := 1; try <= tries; try++ {
		if try > 1 {
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return ctx.Err()
			}
			wait *= 2
		}
		if err = op(); err == nil {
			return nil
		}
	}
	return err
}

// client is the airline's SDK. It retries failed calls itself, quickly,
// to smooth over a dropped connection.
type client struct{ api *fareAPI }

func (c client) fares(ctx context.Context, route string) ([]int, error) {
	var fares []int
	err := retry(ctx, 3, 100*time.Millisecond, func() error {
		var err error
		fares, err = c.api.fares(ctx, route)
		return err
	})
	return fares, err
}

// refresh updates the cached fares for one route, retrying with backoff
// if the airline fails.
func refresh(ctx context.Context, c client, route string) error {
	return retry(ctx, 4, time.Second, func() error {
		_, err := c.fares(ctx, route)
		return err
	})
}

func run() []string {
	// The airline deploys its fare API at the moment the travel site's
	// refresh job starts; the API is back after 10s.
	api := &fareAPI{start: time.Now(), upAt: 10 * time.Second, byRoute: map[string]int{}}
	c := client{api}
	ctx := context.Background()

	routes := make(chan string)
	go func() {
		defer close(routes)
		for i := range 60 {
			routes <- fmt.Sprintf("route-%02d", i)
		}
	}()
	var mu sync.Mutex
	stale := 0
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for r := range routes {
				if refresh(ctx, c, r) != nil {
					mu.Lock()
					stale++ // keep showing yesterday's fares
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	done := time.Since(api.start)

	down := 0
	for _, at := range api.calls {
		if at < api.upAt {
			down++
		}
	}
	return []string{
		fmt.Sprintf("calls while the API was down: %d", down),
		fmt.Sprintf("most calls for one route: %d", slices.Max(slices.Collect(maps.Values(api.byRoute)))),
		fmt.Sprintf("routes left stale: %d of 60", stale),
		fmt.Sprintf("job done after %v", done.Round(10*time.Millisecond)),
	}
}

func main() {
	for _, line := range run() {
		fmt.Println(line)
	}
}
