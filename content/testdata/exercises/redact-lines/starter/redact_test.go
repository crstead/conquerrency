package logs

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestRedactReaderStopsEarly(t *testing.T) {
	// synctest fails with "blocked goroutines remain" if anything the test
	// started is stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		lines := make(chan string, 4)
		lines <- "login ok for ana@example.com"
		lines <- "password reset sent to bo@example.com"
		lines <- "login failed for cy@example.com"
		lines <- "logout ana@example.com"
		close(lines)

		ctx, cancel := context.WithCancel(context.Background())
		out := Redact(ctx, lines)
		if got, want := <-out, "login ok for [email]"; got != want {
			t.Fatalf("first line = %q, want %q", got, want)
		}
		<-out
		synctest.Wait() // let Redact get on with the next line
		cancel()        // the viewer has seen enough, and stops reading
		synctest.Wait()
	})
}
