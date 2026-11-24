package gateway

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestCallWaitsForTheWindow(t *testing.T) {
	// synctest runs this on a fake clock, so the 30 minutes take no real
	// time.
	synctest.Test(t, func(t *testing.T) {
		var c Client
		start := time.Now()
		c.Maintenance(30 * time.Minute)

		var calledAt time.Duration
		err := c.Do(context.Background(), func(context.Context) error {
			calledAt = time.Since(start)
			return nil
		})
		if err != nil {
			t.Errorf("Do = %v", err)
		}
		if calledAt != 30*time.Minute {
			t.Errorf("call made at %v, want when the window ends, at 30m", calledAt)
		}
	})
}
