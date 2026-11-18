package stats

import (
	"sync"
	"time"
)

type Stats struct {
	Count   int
	Total   time.Duration
	Slowest time.Duration
}

// Stats are stored by value, so nobody shares a pointer, and every map
// access is locked. But the read and the write are separate critical
// sections: two Records can read the same Stats, and the second store
// overwrites the first, losing a request.
type Recorder struct {
	mu    sync.Mutex
	stats map[string]Stats
}

func New() *Recorder {
	return &Recorder{stats: map[string]Stats{}}
}

func (r *Recorder) Record(endpoint string, d time.Duration) {
	r.mu.Lock()
	s := r.stats[endpoint]
	r.mu.Unlock()

	s.Count++
	s.Total += d
	s.Slowest = max(s.Slowest, d)

	r.mu.Lock()
	r.stats[endpoint] = s
	r.mu.Unlock()
}

func (r *Recorder) Snapshot() map[string]Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Stats, len(r.stats))
	for endpoint, s := range r.stats {
		out[endpoint] = s
	}
	return out
}
