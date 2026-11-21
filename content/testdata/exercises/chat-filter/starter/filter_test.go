package chat

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestFilterReaderStopsEarly(t *testing.T) {
	// synctest fails with "blocked goroutines remain" if anything the test
	// started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		lines := make(chan string, 4)
		lines <- "gg noob"
		lines <- "nice shot"
		lines <- "trash team"
		lines <- "rematch?"
		close(lines)

		ctx, cancel := context.WithCancel(context.Background())
		out := Filter(ctx, lines)
		if got, want := <-out, "gg ***"; got != want {
			t.Fatalf("first line = %q, want %q", got, want)
		}
		<-out
		synctest.Wait() // let Filter get on with the next line
		cancel()        // the spectator has seen enough, and stops reading
		synctest.Wait()
	})
}
