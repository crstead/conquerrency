package stats

import (
	"sync"
	"sync/atomic"
	"time"
)

type Stats struct {
	Count   int
	Total   time.Duration
	Slowest time.Duration
}

// Every field is atomic, so there's no data race and no update is lost.
// But each field is updated on its own: a Snapshot taken between them
// counts a request in Count and not yet in Total.
type counters struct {
	count   atomic.Int64
	total   atomic.Int64
	slowest atomic.Int64
}

type Recorder struct {
	mu    sync.Mutex
	stats map[string]*counters
}

func New() *Recorder {
	return &Recorder{stats: map[string]*counters{}}
}

func (r *Recorder) Record(endpoint string, d time.Duration) {
	r.mu.Lock()
	c := r.stats[endpoint]
	if c == nil {
		c = &counters{}
		r.stats[endpoint] = c
	}
	r.mu.Unlock()

	c.count.Add(1)
	c.total.Add(int64(d))
	for {
		old := c.slowest.Load()
		if int64(d) <= old || c.slowest.CompareAndSwap(old, int64(d)) {
			break
		}
	}
}

func (r *Recorder) Snapshot() map[string]Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Stats, len(r.stats))
	for endpoint, c := range r.stats {
		out[endpoint] = Stats{
			Count:   int(c.count.Load()),
			Total:   time.Duration(c.total.Load()),
			Slowest: time.Duration(c.slowest.Load()),
		}
	}
	return out
}
