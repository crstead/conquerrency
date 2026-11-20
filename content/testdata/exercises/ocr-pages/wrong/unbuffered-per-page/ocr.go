package ocr

import "sync"

type Page struct {
	Number int
	Image  []byte
}

// A fixed pool sends each text on its page's own unbuffered channel, and
// the sender receives them in page order. The order is right, but a worker
// that finishes a later page is stuck until the sender wants that page, so
// it can't start another one: fewer than workers pages are read at once.
func Read(pages []Page, workers int, read func(Page) string) <-chan string {
	texts := make([]chan string, len(pages))
	for i := range texts {
		texts[i] = make(chan string)
	}
	jobs := make(chan int)
	go func() {
		for i := range pages {
			jobs <- i
		}
		close(jobs)
	}()
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range jobs {
				texts[i] <- read(pages[i])
			}
		})
	}

	out := make(chan string)
	go func() {
		defer close(out)
		for _, c := range texts {
			out <- <-c
		}
		wg.Wait()
	}()
	return out
}
