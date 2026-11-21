package archive

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestArchiveCopiesEveryFolder(t *testing.T) {
	// synctest runs time on a fake clock, and fails if anything the test
	// started is still stuck when it ends.
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		var copied []string
		copyFolder := func(ctx context.Context, folder string) error {
			select {
			case <-time.After(time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
			mu.Lock()
			defer mu.Unlock()
			copied = append(copied, folder)
			return nil
		}
		folders := []string{"smith-v-jones", "acme-merger", "doe-estate", "ray-lease"}
		if err := Archive(context.Background(), folders, 2, copyFolder); err != nil {
			t.Fatalf("Archive = %v, want nil", err)
		}
		slices.Sort(copied)
		if want := []string{"acme-merger", "doe-estate", "ray-lease", "smith-v-jones"}; !slices.Equal(copied, want) {
			t.Errorf("copied %q, want %q", copied, want)
		}
	})
}
