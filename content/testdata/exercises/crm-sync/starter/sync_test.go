package crm

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestSyncAllStopsWhenCancelled(t *testing.T) {
	// synctest runs time on a fake clock, so this takes no real time.
	synctest.Test(t, func(t *testing.T) {
		push := func(ctx context.Context, c Contact) error {
			select {
			case <-time.After(3 * time.Second): // the CRM is slow today
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		pages := [][]Contact{
			{{1, "ana@example.com"}, {2, "bo@example.com"}},
			{{3, "cy@example.com"}},
		}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(time.Second, cancel) // the operator cancels the import
		start := time.Now()
		err := SyncAll(ctx, pages, push)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("SyncAll = %v, want context.Canceled", err)
		}
		if elapsed := time.Since(start); elapsed != time.Second {
			t.Errorf("SyncAll returned after %v, want 1s (when it was cancelled)", elapsed)
		}
	})
}
