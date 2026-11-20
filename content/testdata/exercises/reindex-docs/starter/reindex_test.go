package reindex

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestReindexEverything(t *testing.T) {
	// synctest uses a fake clock, and reports a deadlock at once instead of
	// hanging.
	synctest.Test(t, func(t *testing.T) {
		list := func(ctx context.Context, page int) ([]string, error) {
			if page == 3 {
				return nil, nil
			}
			var ids []string
			for i := range 5 {
				ids = append(ids, fmt.Sprintf("doc-%d-%d", page, i))
			}
			return ids, nil
		}
		var mu sync.Mutex
		indexed := map[string]bool{}
		index := func(ctx context.Context, id string) error {
			time.Sleep(10 * time.Millisecond)
			mu.Lock()
			indexed[id] = true
			mu.Unlock()
			return nil
		}
		if err := Reindex(context.Background(), list, index, 3); err != nil {
			t.Fatalf("Reindex = %v, want nil", err)
		}
		if len(indexed) != 15 {
			t.Errorf("%d documents indexed, want 15", len(indexed))
		}
	})
}
