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

// The send watches ctx, but range waits for the next line regardless: with
// in open and quiet, the cancel never reaches the stage.
func Filter(ctx context.Context, in <-chan string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for line := range in {
			select {
			case out <- censor(line):
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}
