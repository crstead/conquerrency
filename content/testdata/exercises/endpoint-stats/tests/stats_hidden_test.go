package stats

import (
	"sync"
	"testing"
	"time"
)

// latency is how long request i from goroutine g took: 1ms to 1000ms, and
// one request of 2s.
func latency(g, i int) time.Duration {
	if g == 7 && i == 500 {
		return 2 * time.Second
	}
	return time.Duration(i+1) * time.Millisecond
}

func TestManyEndpointsUnderLoad(t *testing.T) {
	r := New()
	endpoints := []string{"/search", "/cart", "/login"}
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 1000 {
				r.Record(endpoints[i%len(endpoints)], latency(g, i))
			}
		})
	}
	wg.Wait()

	got := r.Snapshot()
	want := map[string]Stats{}
	for g := range 8 {
		for i := range 1000 {
			e, d := endpoints[i%len(endpoints)], latency(g, i)
			s := want[e]
			s.Count++
			s.Total += d
			s.Slowest = max(s.Slowest, d)
			want[e] = s
		}
	}
	if len(got) != len(want) {
		t.Errorf("Snapshot has %d endpoints, want %d", len(got), len(want))
	}
	for e, w := range want {
		if g := got[e]; g != w {
			t.Errorf("stats for %s = %+v, want %+v", e, g, w)
		}
	}
}

// A dashboard takes snapshots while requests are still being recorded.
// Every request takes 1ms, so in any consistent snapshot Total is Count
// milliseconds.
func TestSnapshotWhileRecording(t *testing.T) {
	r := New()
	var writers sync.WaitGroup
	for range 4 {
		writers.Go(func() {
			for range 50000 {
				r.Record("/feed", time.Millisecond)
			}
		})
	}
	done := make(chan struct{})
	go func() {
		writers.Wait()
		close(done)
	}()

	last := 0
	bad := 0
	for {
		select {
		case <-done:
			if got := r.Snapshot()["/feed"].Count; got != 200000 {
				t.Errorf("Count = %d after 200000 requests, want 200000", got)
			}
			return
		default:
		}
		s, ok := r.Snapshot()["/feed"]
		if !ok {
			continue
		}
		if s.Count < last {
			t.Errorf("Count went backwards: %d after %d", s.Count, last)
		}
		last = s.Count
		if s.Total != time.Duration(s.Count)*time.Millisecond || s.Slowest != time.Millisecond {
			if bad++; bad <= 3 {
				t.Errorf("snapshot %+v is not from one moment: every request took 1ms, so want Total = Count ms and Slowest = 1ms", s)
			}
		}
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	r := New()
	r.Record("/home", 3*time.Millisecond)
	snap := r.Snapshot()
	r.Record("/home", 9*time.Millisecond)
	r.Record("/about", time.Millisecond)

	if want := (Stats{Count: 1, Total: 3 * time.Millisecond, Slowest: 3 * time.Millisecond}); snap["/home"] != want || len(snap) != 1 {
		t.Errorf("earlier snapshot changed to %+v, want only /home: %+v", snap, want)
	}
	snap["/home"] = Stats{}
	if got := r.Snapshot()["/home"]; got.Count != 2 {
		t.Errorf("changing a snapshot changed the Recorder: /home = %+v", got)
	}
}

func TestEmptyRecorder(t *testing.T) {
	if got := New().Snapshot(); len(got) != 0 {
		t.Errorf("Snapshot of a new Recorder = %v, want empty", got)
	}
}
