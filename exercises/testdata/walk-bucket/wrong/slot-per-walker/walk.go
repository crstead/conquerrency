package bucket

import "sync"

type Entry struct {
	Path  string
	IsDir bool
}

// Counts every walker correctly, but limits walkers instead of listings: a
// walker holds its slot while it takes slots for its subfolders. Once every
// slot is held by a walker waiting for another slot, nothing moves.
func Walk(root string, list func(dir string) []Entry, limit int) <-chan string {
	out := make(chan string)
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	var walk func(dir string)
	walk = func(dir string) {
		defer func() { <-sem }()
		entries := list(dir)
		for _, e := range entries {
			if e.IsDir {
				sem <- struct{}{}
				wg.Go(func() { walk(e.Path) })
			} else {
				out <- e.Path
			}
		}
	}

	sem <- struct{}{}
	wg.Go(func() { walk(root) })
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
