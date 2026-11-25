package sales

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

var errRejected = errors.New("head office: machine not registered")

// office records the batches it's sent, and fails them while failing is
// set.
type office struct {
	mu      sync.Mutex
	batches [][]Sale
	failing bool
}

func (o *office) upload(b []Sale) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.failing {
		return errRejected
	}
	o.batches = append(o.batches, b)
	return nil
}

func (o *office) sales() map[string]int {
	o.mu.Lock()
	defer o.mu.Unlock()
	seen := map[string]int{}
	for _, b := range o.batches {
		for _, s := range b {
			seen[s.Item]++
		}
	}
	return seen
}

func TestCloseTwice(t *testing.T) {
	o := &office{}
	r := New(5, o.upload)
	r.Add(Sale{Item: "cola", Cents: 150})
	if err := r.Close(); err != nil {
		t.Fatalf("Close = %v", err)
	}
	if err := r.Close(); err != nil {
		t.Errorf("second Close = %v, want nil like the first", err)
	}
	if n := len(o.sales()); n != 1 {
		t.Errorf("%d sales uploaded, want 1", n)
	}
}

func TestFailedBatchClosesRecorder(t *testing.T) {
	o := &office{failing: true}
	r := New(2, o.upload)
	if err := r.Add(Sale{Item: "cola", Cents: 150}); err != nil {
		t.Fatalf("first Add = %v, want nil (nothing uploaded yet)", err)
	}
	if err := r.Add(Sale{Item: "water", Cents: 100}); !errors.Is(err, errRejected) {
		t.Fatalf("Add that uploads a rejected batch = %v, want the upload error", err)
	}
	for range 3 {
		if err := r.Add(Sale{Item: "gum", Cents: 50}); !errors.Is(err, ErrClosed) {
			t.Fatalf("Add after a failed upload = %v, want ErrClosed", err)
		}
	}
}

// The final upload, made by Close, fails.
func TestFinalUploadFails(t *testing.T) {
	o := &office{failing: true}
	r := New(5, o.upload)
	r.Add(Sale{Item: "cola", Cents: 150})
	r.Add(Sale{Item: "crisps", Cents: 120})
	if err := r.Close(); !errors.Is(err, errRejected) {
		t.Errorf("Close = %v, want the upload error", err)
	}
	if err := r.Close(); !errors.Is(err, errRejected) {
		t.Errorf("second Close = %v, want the same upload error", err)
	}
	if err := r.Add(Sale{Item: "gum", Cents: 50}); !errors.Is(err, ErrClosed) {
		t.Errorf("Add after Close = %v, want ErrClosed", err)
	}
}

// A Close that arrives while another is uploading waits for it, and
// returns the same result.
func TestCloseWaitsForTheFinalUpload(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	r := New(5, func([]Sale) error {
		close(started)
		<-release
		return errRejected
	})
	r.Add(Sale{Item: "cola", Cents: 150})
	first := make(chan error, 1)
	go func() { first <- r.Close() }()
	<-started
	second := make(chan error, 1)
	go func() { second <- r.Close() }() // the watchdog
	select {
	case err := <-second:
		t.Errorf("a second Close returned %v while the final upload was still running", err)
	case <-time.After(20 * time.Millisecond):
	}
	close(release)
	for i, c := range []chan error{first, second} {
		select {
		case err := <-c:
			if !errors.Is(err, errRejected) {
				t.Errorf("Close %d = %v, want the upload error", i+1, err)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("Close %d hasn't returned 2s after the upload finished", i+1)
		}
	}
}

// Sales come in from many goroutines while the machine shuts down: every
// sale Add accepted is uploaded exactly once.
func TestShutdownUnderLoad(t *testing.T) {
	for round := range 20 {
		o := &office{}
		r := New(4, o.upload)
		var mu sync.Mutex
		accepted := map[string]bool{}
		var wg sync.WaitGroup
		for g := range 8 {
			wg.Go(func() {
				for i := range 25 {
					item := fmt.Sprintf("item-%d-%d", g, i)
					err := r.Add(Sale{Item: item, Cents: 100})
					if errors.Is(err, ErrClosed) {
						return
					}
					if err != nil {
						t.Errorf("Add = %v, want nil or ErrClosed", err)
						return
					}
					mu.Lock()
					accepted[item] = true
					mu.Unlock()
				}
			})
		}
		if round%2 == 0 {
			time.Sleep(time.Millisecond)
		}
		var closers sync.WaitGroup
		for range 2 {
			closers.Go(func() {
				if err := r.Close(); err != nil {
					t.Errorf("Close = %v, want nil", err)
				}
			})
		}
		closers.Wait()
		wg.Wait()
		got := o.sales()
		for item, n := range got {
			if n != 1 {
				t.Fatalf("%s uploaded %d times, want once", item, n)
			}
		}
		for item := range accepted {
			if got[item] != 1 {
				t.Fatalf("%s was accepted by Add but never uploaded", item)
			}
		}
	}
}
