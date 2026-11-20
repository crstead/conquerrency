package archive

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestArchiveCopiesEveryTable(t *testing.T) {
	// synctest runs time on a fake clock, and fails if anything the test
	// started is still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var copied []string
		copyTable := func(ctx context.Context, table string) error {
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
			mu.Lock()
			defer mu.Unlock()
			copied = append(copied, table)
			return nil
		}
		tables := []string{"orders", "invoices", "customers", "refunds"}
		if err := Archive(context.Background(), tables, 2, copyTable); err != nil {
			t.Fatalf("Archive = %v, want nil", err)
		}
		slices.Sort(copied)
		if want := []string{"customers", "invoices", "orders", "refunds"}; !slices.Equal(copied, want) {
			t.Errorf("copied %q, want %q", copied, want)
		}
	})
}
