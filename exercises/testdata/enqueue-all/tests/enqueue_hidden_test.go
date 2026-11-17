package queue

import (
	"testing"
	"testing/synctest"
)

func TestEnqueueHoldsEveryJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := Enqueue([]string{"a", "b", "c"})
		if len(ch) != 3 {
			t.Fatalf("channel holds %d jobs when Enqueue returns, want 3", len(ch))
		}
	})
}

func TestEnqueuePartialReadLeavesNothingRunning(t *testing.T) {
	// If anything is still trying to send when the bubble ends, synctest
	// fails with "blocked goroutines remain".
	synctest.Test(t, func(t *testing.T) {
		ch := Enqueue([]string{"a", "b", "c", "d"})
		if j := <-ch; j != "a" {
			t.Fatalf("first job = %q, want %q", j, "a")
		}
	})
}

func TestEnqueueNoJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if _, ok := <-Enqueue(nil); ok {
			t.Fatal("channel for no jobs should be closed and empty")
		}
	})
}
