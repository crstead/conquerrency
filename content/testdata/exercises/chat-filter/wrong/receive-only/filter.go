package chat

import (
	"context"
	"strings"
)

var banned = map[string]bool{"noob": true, "trash": true}

func censor(line string) string {
	words := strings.Fields(line)
	for i, w := range words {
		if banned[w] {
			words[i] = "***"
		}
	}
	return strings.Join(words, " ")
}

// Waiting for a line watches ctx, but a send nobody receives still blocks
// forever.
func Filter(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for {
			select {
			case line, ok := <-in:
				if !ok {
					return
				}
				out <- censor(line)
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
