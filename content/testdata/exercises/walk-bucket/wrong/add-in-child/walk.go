package bucket

import "sync"

type Entry struct {
	Path  string
	IsDir bool
}

// Each subfolder's walker counts itself in, but only once it starts running.
// Its parent may already have returned and called Done by then: the counter
// can reach 0 in between, and out is closed while walkers still have files.
func Walk(root string, list func(dir string) []Entry, limit int) <-chan string {
	out := make(chan string)
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	var walk func(dir string)
	walk = func(dir string) {
		sem <- struct{}{}
		entries := list(dir)
		<-sem
		for _, e := range entries {
			if e.IsDir {
				go func() {
					wg.Add(1)
					defer wg.Done()
					walk(e.Path)
				}()
			} else {
				out <- e.Path
			}
		}
	}

	wg.Go(func() { walk(root) })
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}
