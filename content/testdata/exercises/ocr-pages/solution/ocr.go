package ocr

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
	// One slot and one ready signal per page: a reader writes its slot and
	// then closes its signal, so whoever receives from the signal sees the
	// text.
	texts := make([]string, len(pages))
	ready := make([]chan struct{}, len(pages))
	for i := range ready {
		ready[i] = make(chan struct{})
	}

	// The readers are started in page order, at most workers at once.
	go func() {
		sem := make(chan struct{}, workers)
		for i, p := range pages {
			sem <- struct{}{}
			go func() {
				defer func() { <-sem }()
				texts[i] = read(p)
				close(ready[i])
			}()
		}
	}()

	// The sender waits for the pages in order, so each text goes out as soon
	// as its page and every earlier one are done, without waiting for the
	// rest.
	out := make(chan string)
	go func() {
		defer close(out)
		for i := range pages {
			<-ready[i]
			out <- texts[i]
		}
	}()
	return out
}
