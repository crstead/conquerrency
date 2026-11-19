package suggest

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestSuggestDeadline(t *testing.T) {
	// synctest uses a fake clock, and fails with "blocked goroutines
	// remain" if anything the test started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		history := func(p string) []string {
			time.Sleep(10 * time.Millisecond)
			return []string{p + "ple"}
		}
		dictionary := func(p string) []string {
			time.Sleep(time.Second)
			return []string{p + "ex", p + "ology"}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		got, err := Suggest(ctx, []Source{history, dictionary}, "ap", 5)
		if len(got) != 1 || got[0] != "apple" || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Suggest = %q, %v, want [apple], DeadlineExceeded", got, err)
		}
		time.Sleep(2 * time.Second) // let every source finish
		synctest.Wait()             // and whatever Suggest started settle
	})
}
