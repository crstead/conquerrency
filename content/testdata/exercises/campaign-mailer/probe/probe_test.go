package main

import (
	"fmt"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// Shutdown can return with accepted emails never sent, and how many
// varies from run to run.
func TestShutdownDropsQueuedEmails(t *testing.T) {
	outcomes := map[int32]bool{}
	for range 20 {
		synctest.Test(t, func(t *testing.T) {
			var sent atomic.Int32
			m := NewMailer(2, 10, func(string) {
				time.Sleep(50 * time.Millisecond)
				sent.Add(1)
			})
			for i := range 10 {
				if err := m.Enqueue(fmt.Sprint(i)); err != nil {
					t.Fatalf("Enqueue = %v", err)
				}
			}
			m.Shutdown()
			outcomes[sent.Load()] = true
			if err := m.Enqueue("late"); err != ErrClosed {
				t.Errorf("Enqueue after Shutdown = %v, want ErrClosed", err)
			}
		})
	}
	if len(outcomes) < 2 {
		t.Errorf("sent counts over 20 runs: %v; expected them to vary", outcomes)
	}
}
