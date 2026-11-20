package logs

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func TestRedactPassesEveryLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		go func() {
			defer close(in)
			for _, l := range []string{"from a@b.io to c@d.io", "no address here", "", "x@y"} {
				time.Sleep(time.Second)
				in <- l
			}
		}()
		var got []string
		for l := range Redact(context.Background(), in) {
			got = append(got, l)
		}
		want := []string{"from [email] to [email]", "no address here", "", "[email]"}
		if !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestRedactEmptyInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		close(in)
		for l := range Redact(context.Background(), in) {
			t.Errorf("got %q from an empty input", l)
		}
	})
}

// The log is a live tail: in stays open, and nothing new arrives.
func TestCancelWhileInputIsQuiet(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		ctx, cancel := context.WithCancel(context.Background())
		out := Redact(ctx, in)
		time.AfterFunc(time.Minute, cancel)
		start := time.Now()
		select {
		case l, ok := <-out:
			if ok {
				t.Errorf("got %q, want nothing", l)
			}
		case <-time.After(time.Hour):
			t.Fatal("out still open an hour after ctx was cancelled")
		}
		if d := time.Since(start); d != time.Minute {
			t.Errorf("out closed after %v, want 1m (when ctx was cancelled)", d)
		}
	})
}

func TestCancelWithNobodyReading(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for range 10 {
			in := make(chan string, 100)
			for range 100 {
				in <- "user@example.com logged in"
			}
			ctx, cancel := context.WithCancel(context.Background())
			out := Redact(ctx, in)
			<-out
			<-out
			<-out
			synctest.Wait()
			cancel()
		}
		synctest.Wait()
	})
}

func TestCancelBeforeAnyLine(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		select {
		case l, ok := <-Redact(ctx, in):
			if ok {
				t.Errorf("got %q from a cancelled stage", l)
			}
		case <-time.After(time.Hour):
			t.Fatal("a stage cancelled from the start never closed its output")
		}
	})
}
