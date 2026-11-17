package words

import "strings"

// Words streams the whitespace-separated words of text, in order, on the
// returned channel, and closes the channel after the last word.
func Words(text string) <-chan string {
	ch := make(chan string)
	go func() {
		// Only the sending goroutine knows when there is nothing more to
		// send, so it closes. Closing is what ends a range over ch.
		defer close(ch)
		for _, w := range strings.Fields(text) {
			ch <- w
		}
	}()
	return ch
}

// Longest returns the longest word in text; the first one if several tie.
func Longest(text string) string {
	longest := ""
	for w := range Words(text) {
		if len(w) > len(longest) {
			longest = w
		}
	}
	return longest
}
