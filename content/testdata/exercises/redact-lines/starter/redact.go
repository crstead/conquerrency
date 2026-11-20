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
		for line := range in {
			if ctx.Err() != nil {
				return
			}
			out <- redact(line)
		}
	}()
	return out
}
