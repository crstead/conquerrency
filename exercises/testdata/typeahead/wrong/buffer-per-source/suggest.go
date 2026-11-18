package suggest

import (
	"context"
	"sync"
)

type Source func(prefix string) []string

// One slot per source covers one unreceived suggestion each, but a source
// sends many: once the buffer is full, the next send blocks forever.
func Suggest(ctx context.Context, sources []Source, prefix string, n int) ([]string, error) {
	out := make(chan string, len(sources))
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
