package main

import (
	"slices"
	"testing"
	"testing/synctest"
)

// Journal 1 (4 transactions, 400ms) is posted at 0s and journal 2 (1
// transaction, 100ms) at 150ms, each in its own goroutine: journal 2
// reaches the books first, at 250ms, and is rejected. importFeed returned
// at 150ms, before either.
func TestJournalsOverlap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{
			"import returned with 0 of 5 transactions in the books",
			"journal 2 rejected: expected journal 1",
			"journal 1 posted: 4 transactions",
			"books: 4 of 5 transactions",
		}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}
