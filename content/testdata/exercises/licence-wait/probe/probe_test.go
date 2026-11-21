package main

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// The designer waits out the export's whole second, then gets the
// licence anyway, long past its deadline.
func TestDesignerWaitsForTheExport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got, want := run(), "designer: got licence 1 after 1s"; got != want {
			t.Errorf("run() = %q, want %q", got, want)
		}
	})
}

// If the licence never comes back, the designer's deadline passes while
// it's in cond.Wait, and nothing ever wakes it: synctest reports that every
// goroutine in the bubble is blocked.
func TestDesignerNeverGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPool(1)
		p.get(context.Background()) // held for good
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		p.get(ctx)
	})
}
