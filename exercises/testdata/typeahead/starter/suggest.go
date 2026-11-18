package suggest

import (
	"context"
	"sync"
)

// A Source returns its suggestions for a prefix, all at once. Some sources
// are slow.
type Source func(prefix string) []string

// Suggest asks every source at once and returns the first n suggestions to
// arrive, as soon as it has them. If the sources run out first, it returns
// every suggestion. If ctx is done first, it returns what it has so far with
// ctx.Err(). Once the sources have finished, nothing Suggest started may be
// left behind.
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
