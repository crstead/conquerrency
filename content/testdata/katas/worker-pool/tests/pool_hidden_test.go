package pool

import (
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// queued returns a closed channel already holding jobs 0..n-1.
func queued(n int) <-chan int {
	jobs := make(chan int, n)
	for j := range n {
		jobs <- j
	}
	close(jobs)
	return jobs
}

type received struct {
	v  int
	at time.Duration
}

// drain receives from results until it's closed, giving up after a minute.
// It returns what arrived, and when results was closed (or -1 if it wasn't).
func drain(t *testing.T, results <-chan int) ([]received, time.Duration) {
	t.Helper()
	if results == nil {
		t.Error("Pool returned a nil channel")
		return nil, -1
	}
	start := time.Now()
	var got []received
	timeout := time.After(time.Minute)
	for {
		select {
		case v, ok := <-results:
			if !ok {
				return got, time.Since(start)
			}
			got = append(got, received{v, time.Since(start)})
		case <-timeout:
			t.Error("the results channel still wasn't closed a minute after jobs was closed and every job done")
			return got, -1
		}
	}
}

func TestEveryJobGivesOneResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 100
		got, _ := drain(t, Pool(queued(n), 4, func(j int) int { return j * 2 }))
		var vs []int
		for _, r := range got {
			vs = append(vs, r.v)
		}
		slices.Sort(vs)
		want := make([]int, n)
		for j := range n {
			want[j] = j * 2
		}
		if !slices.Equal(vs, want) {
			t.Errorf("got %d results, want exactly one f(job) for each of the %d jobs (some were missing, repeated or wrong)", len(vs), n)
		}
	})
}

func TestWorkersBoundTheParallelism(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running, most atomic.Int32
		results := Pool(queued(10), 3, func(j int) int {
			n := running.Add(1)
			for {
				m := most.Load()
				if n <= m || most.CompareAndSwap(m, n) {
					break
				}
			}
			time.Sleep(time.Second)
			running.Add(-1)
			return j
		})
		got, closedAt := drain(t, results)
		if m := most.Load(); m != 3 {
			t.Errorf("with 3 workers, %d calls of f ran at once, want 3", m)
		}
		if len(got) != 10 {
			t.Errorf("got %d results, want 10", len(got))
		}
		if closedAt >= 0 && closedAt != 4*time.Second {
			t.Errorf("10 one-second jobs on 3 workers: results closed after %v, want 4s", closedAt)
		}
	})
}

func TestResultsComeOutAsTheyAreReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make(chan int)
		go func() {
			jobs <- 1
			time.Sleep(10 * time.Second)
			close(jobs)
		}()
		got, closedAt := drain(t, Pool(jobs, 2, func(j int) int { time.Sleep(time.Second); return j }))
		for range jobs {
			// Let the sender finish if Pool didn't.
		}
		if len(got) != 1 {
			t.Fatalf("got %d results, want 1", len(got))
		}
		if got[0].at != time.Second {
			t.Errorf("a one-second job sent at once gave its result after %v, want 1s: send each result as soon as it's ready", got[0].at)
		}
		if closedAt >= 0 && closedAt != 10*time.Second {
			t.Errorf("results was closed after %v, want 10s, when jobs was closed", closedAt)
		}
	})
}

func TestPoolReturnsAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make(chan int)
		var returned atomic.Bool
		go func() {
			results := Pool(jobs, 2, func(j int) int { return j })
			returned.Store(true)
			if results != nil {
				for range results {
				}
			}
		}()
		synctest.Wait()
		if !returned.Load() {
			t.Error("Pool didn't return at once: it should hand back the results channel and work in the background")
		}
		close(jobs)
	})
}
