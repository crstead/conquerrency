package labels

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

type testConn struct{ up time.Duration }

func (c testConn) Serve(ctx context.Context) error {
	select {
	case <-time.After(c.up):
		return errors.New("connection reset by peer")
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestQuickReconnectAfterAnOutage(t *testing.T) {
	// synctest runs this on a fake clock, so it takes no real time.
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		start := time.Now()
		var dials []time.Duration
		dial := func(ctx context.Context) (Conn, error) {
			dials = append(dials, time.Since(start))
			switch n := len(dials); {
			case n <= 8: // the pricing server is down for a few minutes
				return nil, errors.New("connection refused")
			case n == 9: // it's back, but drops the connection an hour later
				return testConn{up: time.Hour}, nil
			case n == 10: // one more refused dial
				return nil, errors.New("connection refused")
			default:
				cancel() // the store closes
				return testConn{up: time.Hour}, nil
			}
		}
		Keep(ctx, dial)
		if len(dials) != 11 {
			t.Fatalf("%d dials, want 11", len(dials))
		}
		if wait := dials[10] - dials[9]; wait != time.Second {
			t.Errorf("after an hour connected, one refused dial was followed by a %v wait, want 1s", wait)
		}
	})
}
