package logs

import (
	"context"
	"strings"
)

// redact replaces every word that looks like an email address with
// "[email]".
func redact(line string) string {
	words := strings.Fields(line)
	for i, w := range words {
		if strings.Contains(w, "@") {
			words[i] = "[email]"
		}
	}
	return strings.Join(words, " ")
}

// Redact is a pipeline stage: it returns a channel carrying each line from
// in, in order, with email addresses redacted, and closes it once in is
// closed. Once ctx is done it stops and closes the channel straight away,
// even if in stays open and nobody reads the channel any more.
func Redact(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for {
			// The stage blocks in two places, waiting for a line and
			// waiting for the reader to take it; both watch ctx.
			var line string
			select {
			case l, ok := <-in:
				if !ok {
					return
				}
				line = l
			case <-ctx.Done():
				return
			}
			select {
			case out <- redact(line):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
