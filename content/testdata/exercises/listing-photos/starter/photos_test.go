package photos

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// replica returns photo after delay, or gives up when ctx is done.
func replica(photo string, delay time.Duration) Replica {
	return func(ctx context.Context, key string) ([]byte, error) {
		select {
		case <-time.After(delay):
			return []byte(photo), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func TestSlowNearestReplica(t *testing.T) {
	// synctest runs this on a fake clock, and reports a deadlock, or a
	// goroutine left stuck, instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		s := &Store{
			Replicas: []Replica{
				replica("from eu-west", time.Second),
				replica("from eu-central", 20*time.Millisecond),
				replica("from us-east", 80*time.Millisecond),
			},
			HedgeAfter: 50 * time.Millisecond,
		}
		start := time.Now()
		photo, err := s.Get(context.Background(), "listing/4471/front.jpg")
		if string(photo) != "from eu-central" || err != nil {
			t.Errorf("Get = %q, %v; want the photo from eu-central", photo, err)
		}
		if d := time.Since(start); d != 70*time.Millisecond {
			t.Errorf("Get returned after %v, want 70ms (asked eu-central at 50ms, which took 20ms)", d)
		}
	})
}
