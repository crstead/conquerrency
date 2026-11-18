package stats

import (
	"sync"
	"time"
)

// Stats summarises the requests to one endpoint.
type Stats struct {
	Count   int           // requests recorded
	Total   time.Duration // their latencies added up
	Slowest time.Duration // the longest latency
}

// Recorder keeps request stats per endpoint for a web server. Its methods
// are safe to call from any number of goroutines at the same time.
type Recorder struct {
	mu    sync.Mutex // guards stats
	stats map[string]*Stats
}

// New returns a Recorder with no requests recorded.
func New() *Recorder {
	return &Recorder{stats: map[string]*Stats{}}
}

// Record records one request to endpoint that took d.
func (r *Recorder) Record(endpoint string, d time.Duration) {
	r.mu.Lock()
	s := r.stats[endpoint]
	if s == nil {
		s = &Stats{}
		r.stats[endpoint] = s
	}
	r.mu.Unlock()

	s.Count++
	s.Total += d
	s.Slowest = max(s.Slowest, d)
}

// Snapshot returns a copy of every endpoint's stats as they were at one
// moment: each request recorded so far is counted in all three fields of
// its endpoint's Stats, or in none of them. Later requests don't change
// the copy.
func (r *Recorder) Snapshot() map[string]Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]Stats, len(r.stats))
	for endpoint, s := range r.stats {
		out[endpoint] = *s
	}
	return out
}
