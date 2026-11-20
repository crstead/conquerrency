package logs

import (
	"context"
	"strings"
)

func redact(line string) string {
	words := strings.Fields(line)
	for i, w := range words {
		if strings.Contains(w, "@") {
			words[i] = "[email]"
		}
	}
	return strings.Join(words, " ")
}

// The send watches ctx, but range waits for the next line regardless: with
// in open and quiet, the cancel never reaches the stage.
func Redact(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for line := range in {
			select {
			case out <- redact(line):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
