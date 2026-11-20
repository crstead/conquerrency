package album

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFailedUploadCallsOffTheRest(t *testing.T) {
	// synctest uses a fake clock, so the minute-long uploads take no real
	// time.
	synctest.Test(t, func(t *testing.T) {
		errQuota := errors.New("storage quota exceeded")
		upload := func(ctx context.Context, photo string) error {
			if photo == "cake.jpg" {
				time.Sleep(time.Second)
				return errQuota
			}
			select {
			case <-time.After(time.Minute):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		start := time.Now()
		photos := []string{"arrival.jpg", "cake.jpg", "speech.jpg", "dance.jpg", "group.jpg"}
		err := UploadAll(context.Background(), photos, upload)
		if !errors.Is(err, errQuota) {
			t.Errorf("UploadAll = %v, want %v", err, errQuota)
		}
		if took := time.Since(start); took != time.Second {
			t.Errorf("UploadAll returned after %v, want 1s, when cake.jpg failed", took)
		}
	})
}
