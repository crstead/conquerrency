package bucket

import "sync"

// Entry is one item in a folder listing: a file or a subfolder.
type Entry struct {
	Path  string
	IsDir bool
}

// Walk lists every folder under root, each folder at the same time as the
// others but at most limit listings at once, and sends the path of every file
// on the returned channel as soon as its folder has been listed. The channel
// is closed once the whole tree has been walked, so callers can range over
// it. limit is at least 1.
func Walk(root string, list func(dir string) []Entry, limit int) <-chan string {
	out := make(chan string)
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup

	var walk func(dir string)
	walk = func(dir string) {
		// Hold a slot for the listing only, never while waiting on anything
		// else, so a walker can always finish and give its slot back.
		sem <- struct{}{}
		entries := list(dir)
		<-sem
		for _, e := range entries {
			if e.IsDir {
				// Every walker is a sender, so every walker is counted. This
				// walker is still counted itself, so the counter can't reach 0
				// before the subfolder's walker is added.
				wg.Go(func() { walk(e.Path) })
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
