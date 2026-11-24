package statements

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestShutdownGivesUpAtItsDeadline(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time, and
	// reports a test that hangs straight away.
	synctest.Test(t, func(t *testing.T) {
		r := NewRenderer(func(ctx context.Context, account string) error {
			<-ctx.Done() // the storage service has stopped answering
			return ctx.Err()
		})
		if err := r.Start("acct-1001"); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		start := time.Now()
		err := r.Shutdown(ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Shutdown = %v, want context.DeadlineExceeded", err)
		}
		if d := time.Since(start); d != 25*time.Second {
			t.Errorf("Shutdown returned after %v, want 25s", d)
		}
	})
}
