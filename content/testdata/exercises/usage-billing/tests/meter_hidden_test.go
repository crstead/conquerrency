package metering

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// billing records what was posted; each post takes took.
type billing struct {
	took  time.Duration
	mu    sync.Mutex
	sizes []int
	calls int
}

func (b *billing) post(batch []Usage) {
	time.Sleep(b.took)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.sizes = append(b.sizes, len(batch))
	for _, u := range batch {
		b.calls += u.Calls
	}
}

func (b *billing) posted() ([]int, int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.Clone(b.sizes), b.calls
}

func TestCloseWaitsForTheLastBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &billing{took: 300 * time.Millisecond}
		m := NewMeter(100, 10*time.Second, b.post)
		for range 30 {
			m.Record(Usage{"acme", 1})
		}
		start := time.Now()
		m.Close()
		took := time.Since(start)
		sizes, calls := b.posted()
		if calls != 30 || !slices.Equal(sizes, []int{30}) {
			t.Errorf("30 usages recorded, then Close: when Close returned, batches of %v had been posted (%d calls billed); want one batch of 30", sizes, calls)
		}
		if took != 300*time.Millisecond {
			t.Errorf("Close took %v, want 300ms: as long as the last post takes, and no longer", took)
		}
	})
}

func TestCloseAfterFullBatches(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &billing{took: 300 * time.Millisecond}
		m := NewMeter(100, 10*time.Second, b.post)
		start := time.Now()
		for range 250 {
			m.Record(Usage{"acme", 2})
		}
		m.Close()
		took := time.Since(start)
		sizes, calls := b.posted()
		if calls != 500 || !slices.Equal(sizes, []int{100, 100, 50}) {
			t.Errorf("250 usages, batches of 100, then Close: when Close returned, batches of %v had been posted (%d calls billed); want [100 100 50] (500 calls)", sizes, calls)
		}
		if took != 900*time.Millisecond {
			t.Errorf("recording 250 usages and closing took %v, want 900ms: Close returns when the third 300ms post is done", took)
		}
	})
}

// Many servers' worth of shutdowns, each with usage from several request
// goroutines just before Close.
func TestNothingRecordedIsLost(t *testing.T) {
	for round := range 20 {
		synctest.Test(t, func(t *testing.T) {
			b := &billing{took: 50 * time.Millisecond}
			m := NewMeter(64, 10*time.Second, b.post)
			var wg sync.WaitGroup
			for range 4 {
				wg.Go(func() {
					for range 25 {
						m.Record(Usage{"acme", 1})
					}
				})
			}
			wg.Wait()
			m.Close()
			if _, calls := b.posted(); calls != 100 {
				t.Fatalf("shutdown %d: 100 usages recorded before Close, %d billed when Close returned", round+1, calls)
			}
		})
	}
}

func TestCloseWithNothingRecorded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &billing{took: 300 * time.Millisecond}
		m := NewMeter(100, 10*time.Second, b.post)
		start := time.Now()
		m.Close()
		if took := time.Since(start); took != 0 {
			t.Errorf("Close with nothing recorded took %v, want no time", took)
		}
		if sizes, _ := b.posted(); len(sizes) > 0 {
			t.Errorf("nothing recorded: posted batches of %v, want none", sizes)
		}
	})
}

func TestMaxWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &billing{took: 300 * time.Millisecond}
		m := NewMeter(100, 10*time.Second, b.post)
		m.Record(Usage{"acme", 1})
		time.Sleep(2 * time.Second)
		m.Record(Usage{"globex", 1})
		time.Sleep(8*time.Second + 300*time.Millisecond)
		synctest.Wait()
		if sizes, _ := b.posted(); !slices.Equal(sizes, []int{2}) {
			t.Errorf("usage at 0s and 2s, maxWait 10s: by 10.3s posted batches of %v, want one of 2", sizes)
		}
		m.Close()
	})
}

func TestRecordDoesntWaitForAPost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := &billing{took: time.Minute}
		m := NewMeter(1, 10*time.Second, b.post)
		m.Record(Usage{"acme", 1})
		synctest.Wait() // the first post is in progress
		start := time.Now()
		for range 100 {
			m.Record(Usage{"acme", 1})
		}
		if took := time.Since(start); took != 0 {
			t.Errorf("100 Records during a slow post took %v, want no time", took)
		}
		m.Close()
	})
}
