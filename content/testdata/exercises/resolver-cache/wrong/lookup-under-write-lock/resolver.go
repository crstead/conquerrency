package dns

import "sync"

type Resolver struct {
	mu     sync.RWMutex
	cache  map[string]string
	lookup func(host string) (string, error)
}

func NewResolver(lookup func(host string) (string, error)) *Resolver {
	return &Resolver{cache: map[string]string{}, lookup: lookup}
}

// Releases the read lock before taking the write lock, so it no longer
// deadlocks, but holds the write lock across the slow upstream call: every
// Resolve, even of cached hosts, waits for it.
func (r *Resolver) Resolve(host string) (string, error) {
	r.mu.RLock()
	addr, ok := r.cache[host]
	r.mu.RUnlock()
	if ok {
		return addr, nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if addr, ok := r.cache[host]; ok {
		return addr, nil
	}
	addr, err := r.lookup(host)
	if err != nil {
		return "", err
	}
	r.cache[host] = addr
	return addr, nil
}
