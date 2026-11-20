package ocr

import (
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// reader reads page i in took[i] seconds of fake time and records how many
// pages were read at once.
type reader struct {
	took     []int
	mu       sync.Mutex
	inFlight int
	most     int
	calls    int
}

func (r *reader) read(p Page) string {
	r.mu.Lock()
	r.inFlight++
	r.calls++
	r.most = max(r.most, r.inFlight)
	r.mu.Unlock()

	time.Sleep(time.Duration(r.took[p.Number-1]) * time.Second)

	r.mu.Lock()
	r.inFlight--
	r.mu.Unlock()
	return text(p.Number)
}

func text(n int) string { return fmt.Sprintf("text of page %d", n) }

func pagesN(n int) []Page {
	var pages []Page
	for i := range n {
		pages = append(pages, Page{Number: i + 1})
	}
	return pages
}

// sentAt works out when each page's text should arrive: pages start in
// order, each as soon as one of the workers is free, and a text goes out
// as soon as its page and every earlier page are done.
func sentAt(took []int, workers int) []time.Duration {
	free := make([]int, workers) // when each worker is next free
	var out []time.Duration
	last := 0
	for _, d := range took {
		w := slices.Index(free, slices.Min(free))
		free[w] += d
		last = max(last, free[w])
		out = append(out, time.Duration(last)*time.Second)
	}
	return out
}

func checkStream(t *testing.T, took []int, workers int) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		r := &reader{took: took}
		want := sentAt(took, workers)
		start := time.Now()
		ch := Read(pagesN(len(took)), workers, r.read)
		if d := time.Since(start); d != 0 {
			t.Fatalf("Read took %v to return; it should return at once", d)
		}
		i := 0
		for got := range ch {
			if i >= len(took) {
				t.Fatalf("got more than %d texts", len(took))
			}
			if got != text(i+1) {
				t.Errorf("text %d = %q, want %q", i+1, got, text(i+1))
			}
			if at := time.Since(start); at != want[i] {
				t.Errorf("workers %d, times %v: page %d arrived after %v, want %v", workers, took, i+1, at, want[i])
			}
			i++
		}
		if i != len(took) {
			t.Errorf("got %d texts, want %d", i, len(took))
		}
		if r.most > workers {
			t.Errorf("%d pages were read at once, want at most %d", r.most, workers)
		}
		if r.calls != len(took) {
			t.Errorf("read called %d times, want %d", r.calls, len(took))
		}
	})
}

func TestReadStreamsInOrder(t *testing.T) {
	checkStream(t, []int{3, 1, 1, 4, 1, 2, 1, 1}, 2)
	checkStream(t, []int{1, 5, 1, 1, 1, 1, 3, 1, 1}, 3)
	checkStream(t, []int{2, 2, 1, 1, 2}, 1)
}

// A long first page doesn't hold up reading: the other workers carry on,
// and everything after it goes out at once when it's done.
func TestReadSlowFirstPage(t *testing.T) {
	checkStream(t, []int{10, 1, 1, 1, 1, 1, 1}, 3)
}

func TestReadUsesEveryWorker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		took := make([]int, 12)
		for i := range took {
			took[i] = 1
		}
		r := &reader{took: took}
		start := time.Now()
		n := 0
		for range Read(pagesN(12), 4, r.read) {
			n++
		}
		if n != 12 || r.most != 4 {
			t.Errorf("12 pages, 4 workers: %d texts, at most %d at once, want 12 and 4", n, r.most)
		}
		if d := time.Since(start); d != 3*time.Second {
			t.Errorf("12 one-second pages with 4 workers took %v, want 3s", d)
		}
	})
}

func TestReadNoPages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &reader{}
		if s, ok := <-Read(nil, 3, r.read); ok {
			t.Fatalf("received %q with no pages; the channel should be closed", s)
		}
	})
}
