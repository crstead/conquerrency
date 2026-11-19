package fanout

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// feed sends jobs 0..count-1 on an unbuffered channel and closes it.
func feed(count int) chan int {
	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for j := range count {
			jobs <- j
		}
	}()
	return jobs
}

func TestEveryJobHandledOnce(t *testing.T) {
	const count, n = 200, 4
	jobs := feed(count)
	var mu sync.Mutex
	handled := map[int]int{}
	Run(jobs, n, func(w, job int) {
		if w < 0 || w >= n {
			t.Errorf("work got worker number %d, want 0 to %d", w, n-1)
		}
		mu.Lock()
		handled[job]++
		mu.Unlock()
	})
	for range jobs {
		// Drain whatever Run left, so the feeder can finish.
	}
	mu.Lock()
	defer mu.Unlock()
	wrong := 0
	for j := range count {
		if handled[j] != 1 {
			if wrong == 0 {
				t.Errorf("job %d was handled %d times by the time Run returned, want once", j, handled[j])
			}
			wrong++
		}
	}
	if wrong > 1 {
		t.Errorf("%d of %d jobs in all weren't handled exactly once by the time Run returned", wrong, count)
	}
}

func TestNWorkersShareTheJobs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 3
		jobs := make(chan int, 10)
		for j := range 10 {
			jobs <- j
		}
		close(jobs)
		var mu sync.Mutex
		busy := map[int]bool{}
		used := map[int]bool{}
		running, most := 0, 0
		overlap := -1 // a worker that was given a job while busy
		start := time.Now()
		Run(jobs, n, func(w, _ int) {
			mu.Lock()
			if busy[w] {
				overlap = w
			}
			busy[w], used[w] = true, true
			running++
			most = max(most, running)
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			busy[w] = false
			running--
			mu.Unlock()
		})
		mu.Lock()
		defer mu.Unlock()
		if overlap >= 0 {
			t.Errorf("worker %d was given a job while still working on another: each worker handles one job at a time", overlap)
		}
		if most != n {
			t.Errorf("with %d workers, %d jobs ran at once, want %d", n, most, n)
		}
		if len(used) != n {
			t.Errorf("%d different workers handled jobs, want all %d", len(used), n)
		}
		if d := time.Since(start); d != 4*time.Second {
			t.Errorf("10 one-second jobs over 3 workers took %v, want 4s", d)
		}
	})
}

func TestReturnsOnlyOnceJobsIsClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make(chan int)
		go func() {
			jobs <- 1
			jobs <- 2
			time.Sleep(5 * time.Second)
			close(jobs)
		}()
		start := time.Now()
		Run(jobs, 2, func(int, int) {})
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("Run returned after %v, want 5s, when jobs was closed", d)
		}
		for range jobs {
		}
	})
}

func TestReturnsOnlyOnceEveryJobIsDone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		jobs := make(chan int, 1)
		jobs <- 3
		close(jobs)
		start := time.Now()
		Run(jobs, 2, func(_, job int) { time.Sleep(time.Duration(job) * time.Second) })
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("Run returned after %v, want 3s, when the last job finished", d)
		}
	})
}
