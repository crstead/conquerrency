package suggest

import (
	"context"
	"sync"
)

type Source func(prefix string) []string

// Nothing leaks, but Suggest now waits for the slowest source before it
// returns, so neither n nor the deadline makes it return early.
func Suggest(ctx context.Context, sources []Source, prefix string, n int) ([]string, error) {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, s := range src(prefix) {
				out <- s
			}
		}()
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	defer func() {
		for range out {
		}
	}()

	var got []string
	for {
		select {
		case s, ok := <-out:
			if !ok {
				return got, nil
			}
			got = append(got, s)
			if len(got) == n {
				return got, nil
			}
		case <-ctx.Done():
			return got, ctx.Err()
		}
	}
}
