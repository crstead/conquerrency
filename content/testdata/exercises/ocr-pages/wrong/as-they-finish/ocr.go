package ocr

import "sync"

type Page struct {
	Number int
	Image  []byte
}

// Sends each text as soon as its page is read: fast, but in the order the
// pages finish, not page order.
func Read(pages []Page, workers int, read func(Page) string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		sem := make(chan struct{}, workers)
		var wg sync.WaitGroup
		for _, p := range pages {
			sem <- struct{}{}
			wg.Go(func() {
				defer func() { <-sem }()
				out <- read(p)
			})
		}
		wg.Wait()
	}()
	return out
}
