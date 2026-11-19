package main

import (
	"testing"
	"testing/synctest"
)

// The first call returns all three errors.
func TestThreeErrorsFit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if n := len(validateAll([]int{4, -1, 7, -2, 9, -3})); n != 3 {
			t.Fatalf("got %d errors, want 3", n)
		}
	})
}

// The second call never returns: the fourth error has nowhere to go.
func TestFourErrorsDeadlock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		validateAll([]int{-1, -2, -3, -4, 5})
	})
}
