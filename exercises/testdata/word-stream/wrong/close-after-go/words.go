package words

import "strings"

// Closes outside the sending goroutine: the close isn't ordered after the
// sends, so the goroutine panics with "send on closed channel".
func Words(text string) <-chan string {
	ch := make(chan string)
	go func() {
		for _, w := range strings.Fields(text) {
			ch <- w
		}
	}()
	defer close(ch)
	return ch
}

func Longest(text string) string {
	longest := ""
	for w := range Words(text) {
		if len(w) > len(longest) {
			longest = w
		}
	}
	return longest
}
