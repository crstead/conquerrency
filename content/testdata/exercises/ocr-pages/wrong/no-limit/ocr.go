package ocr

type Page struct {
	Number int
	Image  []byte
}

// Streams in page order with a buffered channel per page, but starts every
// page at once, ignoring workers.
func Read(pages []Page, workers int, read func(Page) string) <-chan string {
	texts := make([]chan string, len(pages))
	for i, p := range pages {
		texts[i] = make(chan string, 1)
		go func() { texts[i] <- read(p) }()
	}
	out := make(chan string)
	go func() {
		defer close(out)
		for _, c := range texts {
			out <- <-c
		}
	}()
	return out
}
