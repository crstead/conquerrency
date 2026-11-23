package chat

import (
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func messages(n int) []string {
	ms := make([]string, n)
	for i := range ms {
		ms[i] = fmt.Sprintf("m%d", i)
	}
	return ms
}

func collect(out <-chan string) []string {
	var got []string
	for m := range out {
		got = append(got, m)
	}
	return got
}

func check(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		i := 0
		for i < len(got) && i < len(want) && got[i] == want[i] {
			i++
		}
		t.Fatalf("got %d messages, want %d; first difference at position %d", len(got), len(want), i)
	}
}

func TestFarBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)
		want := messages(5000)
		for _, m := range want {
			in <- m
		}
		close(in)
		check(t, collect(out), want)
	})
}

func TestNothingSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)
		close(in)
		check(t, collect(out), nil)
	})
}

// synctest.Wait returns only once every goroutine in the bubble is blocked,
// so it never returns while Outbox's goroutine is busy going round its loop
// (the test then hits the timeout).
func TestBlocksWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)
		synctest.Wait() // nothing queued, nothing sent
		in <- "a"
		in <- "b"
		synctest.Wait() // two queued, client not reading
		if m := <-out; m != "a" {
			t.Fatalf("first message received = %q, want \"a\"", m)
		}
		close(in)
		synctest.Wait() // in closed, one still queued, client not reading
		check(t, collect(out), []string{"b"})
	})
}

func TestDeliversQueueAfterClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)
		want := messages(20)
		for _, m := range want {
			in <- m
		}
		close(in)
		time.Sleep(time.Second)
		check(t, collect(out), want)
	})
}

// The hub sends a message every millisecond; the client takes 3ms over each
// one. The hub must never be held up, so it finishes after exactly 300ms of
// fake time.
func TestSlowClient(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan string)
		out := Outbox(in)
		want := messages(300)
		hubTook := make(chan time.Duration, 1)
		go func() {
			start := time.Now()
			for _, m := range want {
				time.Sleep(time.Millisecond)
				in <- m
			}
			hubTook <- time.Since(start)
			close(in)
		}()
		var got []string
		for m := range out {
			time.Sleep(3 * time.Millisecond)
			got = append(got, m)
		}
		check(t, got, want)
		if d := <-hubTook; d != 300*time.Millisecond {
			t.Fatalf("the hub took %v to send 300 messages 1ms apart, want 300ms; it was held up by the slow client", d)
		}
	})
}

// Real goroutines and a real clock: the hub and the client run in parallel.
func TestInParallel(t *testing.T) {
	in := make(chan string)
	out := Outbox(in)
	want := messages(20000)
	go func() {
		for _, m := range want {
			in <- m
		}
		close(in)
	}()
	var got []string
	for m := range out {
		got = append(got, m)
		if len(got)%1000 == 0 {
			time.Sleep(time.Millisecond)
		}
	}
	check(t, got, want)
}
