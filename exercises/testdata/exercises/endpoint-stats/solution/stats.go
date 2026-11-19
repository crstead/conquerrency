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
	// mu guards the map and every Stats it points to. Locking only the
	// map lookup isn't enough: the pointer leads every caller for the
	// same endpoint to the same Stats, so its fields are shared state too.
	mu    sync.Mutex
	stats map[string]*Stats
}

// New returns a Recorder with no requests recorded.
func New() *Recorder {
	return &Recorder{stats: map[string]*Stats{}}
}

// Record records one request to endpoint that took d.
func (r *Recorder) Record(endpoint string, d time.Duration) {
	// One critical section from lookup to the last field: no other Record
	// can update the same Stats at the same time, and Snapshot sees either
	// all of this request or none of it.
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
