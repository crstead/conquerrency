package migrate

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type tracker struct {
	mu       sync.Mutex
	active   int
	migrated []string
}

// fake returns a MigrateFunc where each shard takes d, the shards in fail
// fail after their own delay with their own error, and a called-off shard
// takes rollback to undo its partial work before returning ctx.Err().
func fake(tr *tracker, d, rollback time.Duration, fail map[string]time.Duration) MigrateFunc {
	return func(ctx context.Context, shard string) error {
		tr.mu.Lock()
		tr.active++
		tr.mu.Unlock()
		defer func() {
			tr.mu.Lock()
			tr.active--
			tr.mu.Unlock()
		}()
		if f, ok := fail[shard]; ok {
			time.Sleep(f)
			return fmt.Errorf("%s exploded", shard)
		}
		select {
		case <-time.After(d):
			tr.mu.Lock()
			tr.migrated = append(tr.migrated, shard)
			tr.mu.Unlock()
			return nil
		case <-ctx.Done():
			time.Sleep(rollback)
			return ctx.Err()
		}
	}
}

func shards(n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("s%d", i))
	}
	return out
}

func TestAllShardsMigrate(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		start := time.Now()
		if err := MigrateAll(context.Background(), shards(6), fake(tr, time.Second, 0, nil)); err != nil {
			t.Fatalf("MigrateAll = %v, want nil", err)
		}
		if len(tr.migrated) != 6 {
			t.Errorf("%d shards migrated, want 6", len(tr.migrated))
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("MigrateAll took %v, want 1s: the shards run at the same time", took)
		}
	})
}

func TestFirstFailureIsReported(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		fail := map[string]time.Duration{"s3": time.Second, "s5": 3 * time.Second}
		start := time.Now()
		err := MigrateAll(context.Background(), shards(8), fake(tr, time.Hour, 0, fail))
		if err == nil || err.Error() != "shard s3: s3 exploded" {
			t.Errorf("MigrateAll = %v, want shard s3: s3 exploded", err)
		}
		if errors.Is(err, context.Canceled) {
			t.Errorf("MigrateAll reported a called-off shard: %v", err)
		}
		if took := time.Since(start); took != 3*time.Second {
			// s5 ignores ctx and fails at 3s; everything else stops at 1s.
			t.Errorf("MigrateAll took %v, want 3s (s3 failed at 1s; s5, which ignores being called off, fails at 3s)", took)
		}
	})
}

func TestWaitsForRollbacks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		err := MigrateAll(context.Background(), shards(5), fake(tr, time.Hour, 500*time.Millisecond, map[string]time.Duration{"s0": time.Second}))
		tr.mu.Lock()
		active := tr.active
		tr.mu.Unlock()
		if active != 0 {
			t.Errorf("MigrateAll returned while %d shards were still rolling back", active)
		}
		if err == nil || !strings.HasPrefix(err.Error(), "shard s0: ") {
			t.Errorf("MigrateAll = %v, want shard s0's error", err)
		}
	})
}

func TestCallerCancels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(2*time.Second, cancel)
		start := time.Now()
		err := MigrateAll(ctx, shards(6), fake(tr, time.Hour, 0, nil))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("MigrateAll = %v after the caller cancelled, want an error wrapping context.Canceled", err)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("MigrateAll returned after %v, want 2s", took)
		}
	})
}

func TestNoShards(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := MigrateAll(context.Background(), nil, fake(&tracker{}, time.Second, 0, nil)); err != nil {
			t.Errorf("MigrateAll(no shards) = %v, want nil", err)
		}
	})
}
