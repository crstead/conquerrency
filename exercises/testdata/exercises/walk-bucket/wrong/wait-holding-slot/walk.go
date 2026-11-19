package bucket

import "sync"

type Entry struct {
	Path  string
	IsDir bool
}

// Each walker waits for its subfolders' walkers before returning, which is
// fine, but it holds its listing slot while it waits: with a small limit, the
// slots fill up with waiting parents and their children can never list.
func Walk(root string, list func(dir string) []Entry, limit int) <-chan string {
	out := make(chan string)
	sem := make(chan struct{}, limit)

	var walk func(dir string)
	walk = func(dir string) {
		sem <- struct{}{}
		defer func() { <-sem }()
		var subs sync.WaitGroup
		for _, e := range list(dir) {
			if e.IsDir {
				subs.Go(func() { walk(e.Path) })
			} else {
				out <- e.Path
			}
		}
		subs.Wait()
	}

	go func() {
		walk(root)
		close(out)
	}()
	return out
}
