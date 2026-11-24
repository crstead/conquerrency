package labels

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

var errRefused = errors.New("pricing server: connection refused")

// conn is a fake connection that drops after up, or stays up until ctx is
// done if up is 0.
type conn struct{ up time.Duration }

func (c conn) Serve(ctx context.Context) error {
	var drop <-chan time.Time
	if c.up > 0 {
		drop = time.After(c.up)
	}
	select {
	case <-drop:
		return errors.New("connection reset by peer")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// server plays out a script: each entry is one dial's outcome, a failure
// (-1) or a connection that stays up that long (0 for until ctx is done).
// Dials beyond the script fail. It records when each dial was made.
type server struct {
	script []time.Duration
	start  time.Time
	dials  []time.Duration
}

func (s *server) dial(ctx context.Context) (Conn, error) {
	n := len(s.dials)
	s.dials = append(s.dials, time.Since(s.start))
	if n >= len(s.script) || s.script[n] < 0 {
		return nil, errRefused
	}
	return conn{up: s.script[n]}, nil
}

const fail = -1

func failures(n int) []time.Duration {
	var s []time.Duration
	for range n {
		s = append(s, fail)
	}
	return s
}

func seconds(ss ...int) []time.Duration {
	var ds []time.Duration
	for _, s := range ss {
		ds = append(ds, time.Duration(s)*time.Second)
	}
	return ds
}

// keep runs Keep against the script until stop, and returns its error.
func keep(t *testing.T, s *server, stop time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), stop)
	defer cancel()
	s.start = time.Now()
	err := Keep(ctx, s.dial)
	if d := time.Since(s.start); d != stop {
		t.Errorf("ctx done at %v, but Keep returned at %v", stop, d)
	}
	return err
}

func TestBacksOffDuringAnOutage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &server{script: append(failures(8), 0)}
		if err := keep(t, s, 10*time.Minute); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Keep = %v, want context.DeadlineExceeded", err)
		}
		want := seconds(0, 1, 3, 7, 15, 31, 63, 123, 183)
		if !slices.Equal(s.dials, want) {
			t.Errorf("8 failed dials, then a connection: dialled at %v, want %v (waits 1s, 2s, 4s … up to 1m)", s.dials, want)
		}
	})
}

func TestEachOutageStartsAfresh(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// A long outage, then 10s connected, then one failed dial.
		script := append(failures(8), 10*time.Second, fail, 0)
		s := &server{script: script}
		keep(t, s, 10*time.Minute)
		want := seconds(0, 1, 3, 7, 15, 31, 63, 123, 183, 193, 194)
		if !slices.Equal(s.dials, want) {
			t.Errorf("after a long outage the connection drops at 193s and one dial fails: dialled at %v, want %v (a 1s wait after that failure)", s.dials, want)
		}
	})
}

func TestShortOutagesAfterALongOne(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		script := append(failures(7), 5*time.Second, fail, fail, 5*time.Second, fail, 0)
		s := &server{script: script}
		keep(t, s, 10*time.Minute)
		want := seconds(0, 1, 3, 7, 15, 31, 63, 123, 128, 129, 131, 136, 137)
		if !slices.Equal(s.dials, want) {
			t.Errorf("dialled at %v, want %v", s.dials, want)
		}
	})
}

func TestDropIsRedialledAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &server{script: []time.Duration{3 * time.Second, 4 * time.Second, 0}}
		keep(t, s, time.Minute)
		if want := seconds(0, 3, 7); !slices.Equal(s.dials, want) {
			t.Errorf("connections dropping after 3s and 4s: dialled at %v, want %v", s.dials, want)
		}
	})
}

func TestStopsWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &server{}
		err := keep(t, s, 5500*time.Millisecond)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Keep = %v, want context.DeadlineExceeded", err)
		}
		if want := seconds(0, 1, 3); !slices.Equal(s.dials, want) {
			t.Errorf("dialled at %v, want %v", s.dials, want)
		}
	})
}
