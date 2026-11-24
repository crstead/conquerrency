package telemetry

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetriesThroughADeadSpot(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		var tries []time.Duration
		send := func(ctx context.Context, b Batch) error {
			tries = append(tries, time.Since(start))
			if time.Since(start) < 10*time.Minute { // no signal under the bridge
				return errors.New("network unreachable")
			}
			return nil
		}
		batches := make(chan Batch, 1)
		batches <- Batch{Van: "VN-0142", Seq: 1}
		close(batches)
		if err := Run(context.Background(), batches, send); err != nil {
			t.Fatalf("Run = %v, want nil", err)
		}
		for i := 1; i < len(tries); i++ {
			d := min(base<<(i-1), maxDelay)
			if wait := tries[i] - tries[i-1]; wait < d/2 || wait > d {
				t.Errorf("wait before retry %d was %v, want between %v and %v", i, wait, d/2, d)
			}
		}
	})
}
