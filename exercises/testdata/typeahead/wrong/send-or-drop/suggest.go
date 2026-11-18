package suggest

import (
	"context"
	"sync"
)

type Source func(prefix string) []string

// A send with a default never blocks, but it also gives up whenever Suggest
// isn't waiting at that exact moment, for example while it appends the
// previous suggestion. Suggestions are lost, and how many depends on
// scheduling and GOMAXPROCS.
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
				default:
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
