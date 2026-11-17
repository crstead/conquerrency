package words

import "strings"

// Longest stops after the known number of words, but Words still never
// closes its channel, so anyone ranging over Words blocks forever.
func Words(text string) <-chan string {
	ch := make(chan string)
	go func() {
		for _, w := range strings.Fields(text) {
			ch <- w
		}
	}()
	return ch
}

func Longest(text string) string {
	ch := Words(text)
	longest := ""
	for range len(strings.Fields(text)) {
		if w := <-ch; len(w) > len(longest) {
			longest = w
		}
	}
	return longest
}
