package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// With the fake clock, the timings are exact: push gets alert 20 only once
// the email digest has made room for it, 1.5s after the burst began.
func TestPushWaitsForEmail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := &Hub{}
		start := time.Now()
		email := h.Subscribe()
		emailDone := make(chan struct{})
		go func() {
			defer close(emailDone)
			for range email {
				time.Sleep(100 * time.Millisecond)
			}
		}()
		push := h.Subscribe()
		got := make(chan time.Duration)
		go func() {
			var last time.Duration
			for range push {
				last = time.Since(start)
			}
			got <- last
		}()
		for seq := 1; seq <= 20; seq++ {
			h.Publish(Alert{Service: "orders-db", Seq: seq})
		}
		h.Close()
		if d := <-got; d != 1500*time.Millisecond {
			t.Errorf("push got alert 20 after %v, the probe expected 1.5s", d)
		}
		<-emailDone
	})
}

func TestRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		run()
	})
}
