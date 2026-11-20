package migrate

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFailedShardIsReported(t *testing.T) {
	// synctest uses a fake clock, so the slow migrations take no real time.
	synctest.Test(t, func(t *testing.T) {
		errLock := errors.New("lock wait timeout")
		migrate := func(ctx context.Context, shard string) error {
			if shard == "eu-2" {
				time.Sleep(time.Second)
				return errLock
			}
			select {
			case <-time.After(time.Minute):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		err := MigrateAll(context.Background(), []string{"eu-1", "eu-2", "us-1", "us-2"}, migrate)
		if !errors.Is(err, errLock) || err.Error() != "shard eu-2: lock wait timeout" {
			t.Errorf("MigrateAll = %v, want shard eu-2: lock wait timeout", err)
		}
	})
}
