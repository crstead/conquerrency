package main

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// On a fake clock: ten calls at a time, each taking 20ms, so all 100 are
// made within 200ms, ten times the vault's limit.
func TestAllCallsInTheFirstSecond(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		want := []string{"most at once: 10", "busiest second: 100 calls"}
		if got := run(); !slices.Equal(got, want) {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}

func TestLastCallAt180ms(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var cards []string
		for range 100 {
			cards = append(cards, "4111 1111 1111 0000")
		}
		v := &vault{start: time.Now()}
		tokeniseAll(cards, v)
		if last := slices.Max(v.calls); last != 180*time.Millisecond {
			t.Errorf("last call made at %v, want 180ms", last)
		}
	})
}
