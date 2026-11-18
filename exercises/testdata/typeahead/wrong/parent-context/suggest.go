package suggest

import (
	"context"
	"sync"
)

type Source func(prefix string) []string

// Selecting on the caller's ctx frees the senders when the deadline passes,
// but not when Suggest returns because it has n suggestions: that ctx may
// never be done, and the senders block forever.
func Suggest(ctx context.Context, sources []Source, prefix string, n int) ([]string, error) {
	out := make(chan string)
	var wg sync.WaitGroup
	for _, src := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, s := range src(prefix) {
				select {
				case out <- s:
				case <-ctx.Done():
					return
				}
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
