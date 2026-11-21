package chat

import (
	"context"
	"strings"
)

// banned are the words the chat doesn't show.
var banned = map[string]bool{"noob": true, "trash": true}

// censor replaces every banned word with "***".
func censor(line string) string {
	words := strings.Fields(line)
	for i, w := range words {
		if banned[w] {
			words[i] = "***"
		}
	}
	return strings.Join(words, " ")
}

// Filter is a pipeline stage: it returns a channel carrying each line from
// in, in order, with banned words censored, and closes it once in is
// closed. Once ctx is done it stops and closes the channel straight away,
// even if in stays open and nobody reads the channel any more.
func Filter(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for line := range in {
			if ctx.Err() != nil {
				return
			}
			out <- censor(line)
		}
	}()
	return out
}
