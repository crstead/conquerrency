package main

import (
	"strings"
	"testing"
)

// Small documents, so the race detector sees the unsynchronised map writes
// before the runtime's own concurrent-write check has a chance to crash.
func TestCountWordsRaces(t *testing.T) {
	docs := make([]string, 4)
	for i := range docs {
		docs[i] = strings.Repeat("the quick brown fox ", 10)
	}
	countWords(docs)
}
