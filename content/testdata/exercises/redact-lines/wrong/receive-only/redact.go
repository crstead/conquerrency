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

// Waiting for a line watches ctx, but a send nobody receives still blocks
// forever.
func Redact(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for {
			select {
			case line, ok := <-in:
				if !ok {
					return
				}
				out <- redact(line)
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
