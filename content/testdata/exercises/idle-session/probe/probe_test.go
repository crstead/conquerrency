package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// While alice keeps talking, every Stop finds the timer running and returns
// true, so nothing is drained and watch returns when msgs is closed.
func TestNoIdleNoHang(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		msgs := make(chan string)
		done := make(chan struct{})
		go func() {
			watch("bob", msgs, 100*time.Millisecond)
			close(done)
		}()
		for range 5 {
			msgs <- "hi"
			time.Sleep(50 * time.Millisecond)
		}
		close(msgs)
		<-done
	})
}

// After the idle case has received the timer's value, the next message's
// Stop returns false and the drain waits for a value that never comes:
// synctest reports every goroutine in the bubble blocked.
func TestMessageAfterIdleDeadlocks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) { run() })
}
