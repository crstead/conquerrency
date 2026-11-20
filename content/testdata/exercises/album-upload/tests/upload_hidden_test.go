package album

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// tracker counts uploads that are running, and the most at once.
type tracker struct {
	mu          sync.Mutex
	active, max int
	done        []string
}

func (tr *tracker) start() {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.active++
	tr.max = max(tr.max, tr.active)
}

func (tr *tracker) stop(photo string, ok bool) {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	tr.active--
	if ok {
		tr.done = append(tr.done, photo)
	}
}

func (tr *tracker) running() int {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return tr.active
}

// slowUpload takes d per photo; failing photos fail after their own delay.
// Once ctx is done it takes cleanup to tidy up a partial upload, then
// returns ctx.Err().
func slowUpload(tr *tracker, d, cleanup time.Duration, fail map[string]time.Duration, errFail error) UploadFunc {
	return func(ctx context.Context, photo string) error {
		tr.start()
		if f, ok := fail[photo]; ok {
			time.Sleep(f)
			tr.stop(photo, false)
			return errFail
		}
		select {
		case <-time.After(d):
			tr.stop(photo, true)
			return nil
		case <-ctx.Done():
			time.Sleep(cleanup)
			tr.stop(photo, false)
			return ctx.Err()
		}
	}
}

func photos(n int) []string {
	var out []string
	for i := range n {
		out = append(out, fmt.Sprintf("img%02d.jpg", i))
	}
	return out
}

func TestAllSucceedFourAtATime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		start := time.Now()
		err := UploadAll(context.Background(), photos(10), slowUpload(tr, time.Second, 0, nil, nil))
		if err != nil {
			t.Fatalf("UploadAll = %v, want nil", err)
		}
		if len(tr.done) != 10 {
			t.Errorf("%d photos uploaded, want 10", len(tr.done))
		}
		if tr.max != 4 {
			t.Errorf("at most %d uploads ran at once, want 4", tr.max)
		}
		if took := time.Since(start); took != 3*time.Second {
			t.Errorf("10 one-second uploads, 4 at a time, took %v, want 3s", took)
		}
	})
}

func TestNoPhotos(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if err := UploadAll(context.Background(), nil, slowUpload(&tracker{}, time.Second, 0, nil, nil)); err != nil {
			t.Errorf("UploadAll(no photos) = %v, want nil", err)
		}
	})
}

func TestFailureCallsOffRunningAndWaitingUploads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errCorrupt := errors.New("corrupt file")
		tr := &tracker{}
		up := slowUpload(tr, time.Hour, 0, map[string]time.Duration{"img01.jpg": 2 * time.Second}, errCorrupt)
		start := time.Now()
		err := UploadAll(context.Background(), photos(12), up)
		if !errors.Is(err, errCorrupt) {
			t.Errorf("UploadAll = %v, want the failed upload's error %v", err, errCorrupt)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("UploadAll returned after %v, want 2s, when img01 failed", took)
		}
		if len(tr.done) != 0 {
			t.Errorf("%d photos were still uploaded after the failure: %q", len(tr.done), tr.done)
		}
	})
}

func TestWaitsForCalledOffUploadsToStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errNet := errors.New("connection reset")
		tr := &tracker{}
		up := slowUpload(tr, time.Hour, 300*time.Millisecond, map[string]time.Duration{"img02.jpg": time.Second}, errNet)
		err := UploadAll(context.Background(), photos(6), up)
		if n := tr.running(); n != 0 {
			t.Errorf("UploadAll returned while %d uploads were still running", n)
		}
		if !errors.Is(err, errNet) {
			t.Errorf("UploadAll = %v, want %v", err, errNet)
		}
	})
}

func TestCallerCancels(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := &tracker{}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		start := time.Now()
		err := UploadAll(ctx, photos(8), slowUpload(tr, time.Hour, 0, nil, nil))
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("UploadAll = %v, want DeadlineExceeded", err)
		}
		if took := time.Since(start); took != 5*time.Second {
			t.Errorf("UploadAll returned after %v, want 5s", took)
		}
	})
}
