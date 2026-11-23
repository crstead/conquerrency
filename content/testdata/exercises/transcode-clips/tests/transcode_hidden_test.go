package video

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// cdn is a fake transcoding service. A transcode takes took; if honourCtx
// is set it gives up when its context is done, otherwise it always
// completes. Files named in broken fail.
type cdn struct {
	took      time.Duration
	honourCtx bool
	broken    map[string]bool

	mu      sync.Mutex
	started []string
	inside  int
	most    int
}

func (c *cdn) transcode(ctx context.Context, file string) (string, error) {
	c.mu.Lock()
	c.started = append(c.started, file)
	c.inside++
	c.most = max(c.most, c.inside)
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.inside--
		c.mu.Unlock()
	}()

	if c.honourCtx {
		select {
		case <-time.After(c.took):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	} else {
		time.Sleep(c.took)
	}
	if c.broken[file] {
		return "", errors.New("transcode failed: 500")
	}
	return "cdn/" + file, nil
}

func names(n int) []string {
	var fs []string
	for i := range n {
		fs = append(fs, fmt.Sprintf("p%02d", i))
	}
	return fs
}

func urlsOf(files ...string) []string {
	var us []string
	for _, f := range files {
		us = append(us, "cdn/"+f)
	}
	slices.Sort(us)
	return us
}

func TestTranscodeAllTranscodesEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cdn{took: time.Second}
		start := time.Now()
		got, err := TranscodeAll(context.Background(), names(10), 3, c.transcode)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		slices.Sort(got)
		if want := urlsOf(names(10)...); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
		if c.most != 3 {
			t.Errorf("at most %d transcodes at once, want 3", c.most)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("took %v, want 4s", d)
		}
	})
}

func TestTranscodeAllSkipsFailures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cdn{took: time.Second, broken: map[string]bool{"p01": true, "p03": true}}
		got, err := TranscodeAll(context.Background(), names(5), 2, c.transcode)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		slices.Sort(got)
		if want := urlsOf("p00", "p02", "p04"); !slices.Equal(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestTranscodeAllNoFiles(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got, err := TranscodeAll(context.Background(), nil, 4, (&cdn{took: time.Second}).transcode)
		if len(got) != 0 || err != nil {
			t.Fatalf("TranscodeAll = %q, %v, want nothing, nil", got, err)
		}
	})
}

// Transcodes in progress at the cancel complete, and their URLs must be kept;
// no new transcode may start after it.
func TestCancelKeepsTranscodesInProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cdn{took: time.Second}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(1500*time.Millisecond, cancel)
		start := time.Now()
		got, err := TranscodeAll(ctx, names(12), 3, c.transcode)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
		slices.Sort(got)
		if want := urlsOf(names(6)...); !slices.Equal(got, want) {
			t.Errorf("got %q, want the 6 transcoded (3 before the cancel, 3 in progress)", got)
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("returned after %v, want 2s (when the transcodes in progress finished)", d)
		}
		if len(c.started) != 6 {
			t.Errorf("%d transcodes started, want 6 (none after the cancel)", len(c.started))
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}

func TestCancelWithTranscodesThatStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := &cdn{took: time.Second, honourCtx: true}
		ctx, cancel := context.WithCancel(context.Background())
		time.AfterFunc(2500*time.Millisecond, cancel)
		start := time.Now()
		got, err := TranscodeAll(ctx, names(20), 4, c.transcode)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
		slices.Sort(got)
		if want := urlsOf(names(8)...); !slices.Equal(got, want) {
			t.Errorf("got %q, want the 8 finished before the cancel", got)
		}
		if d := time.Since(start); d != 2500*time.Millisecond {
			t.Errorf("returned after %v, want 2.5s", d)
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}

func TestManyCancelledRunsLeaveNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for i := range 10 {
			c := &cdn{took: time.Duration(i+1) * 100 * time.Millisecond}
			ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
			got, err := TranscodeAll(ctx, names(30), 5, c.transcode)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("run %d: err = %v, want context.DeadlineExceeded", i, err)
			}
			if len(got) != len(c.started) {
				t.Errorf("run %d: %d URLs returned but %d transcodes started (and every transcode succeeds)", i, len(got), len(c.started))
			}
			for _, u := range got {
				if !strings.HasPrefix(u, "cdn/") {
					t.Errorf("run %d: returned %q, want only URLs of transcoded files (cdn/<file>)", i, u)
				}
			}
		}
		time.Sleep(time.Hour)
		synctest.Wait()
	})
}
