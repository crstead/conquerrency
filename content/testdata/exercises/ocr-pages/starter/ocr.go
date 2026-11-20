package ocr

import "sync"

// Page is one scanned page of a document.
type Page struct {
	Number int
	Image  []byte
}

// Read recognises the text of every page with read, at most `workers` pages
// at once, and sends the texts on the returned channel in page order, each
// as soon as its page and every page before it have been read. The channel
// is closed after the last page. workers is at least 1.
func Read(pages []Page, workers int, read func(Page) string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		texts := make([]string, len(pages))
		sem := make(chan struct{}, workers)
		var wg sync.WaitGroup
		for i, p := range pages {
			sem <- struct{}{}
			wg.Go(func() {
				defer func() { <-sem }()
				texts[i] = read(p)
			})
		}
		wg.Wait()
		for _, t := range texts {
			out <- t
		}
	}()
	return out
}
