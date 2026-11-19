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

// The update happens under a read lock because the map itself isn't
// written. But read locks don't exclude each other: two Records for the
// same endpoint update the same Stats at once, a data race.
type Recorder struct {
	mu    sync.RWMutex
	stats map[string]*Stats
}

func New() *Recorder {
	return &Recorder{stats: map[string]*Stats{}}
}

func (r *Recorder) Record(endpoint string, d time.Duration) {
	r.mu.RLock()
	if s := r.stats[endpoint]; s != nil {
		s.Count++
		s.Total += d
		s.Slowest = max(s.Slowest, d)
		r.mu.RUnlock()
		return
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.stats[endpoint]
	if s == nil {
		s = &Stats{}
		r.stats[endpoint] = s
	}
	s.Count++
	s.Total += d
	s.Slowest = max(s.Slowest, d)
}

func (r *Recorder) Snapshot() map[string]Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Stats, len(r.stats))
	for endpoint, s := range r.stats {
		out[endpoint] = *s
	}
	return out
}
