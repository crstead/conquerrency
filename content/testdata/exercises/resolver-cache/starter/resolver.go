package dns

import "sync"

// Resolver caches host name lookups in front of a slow upstream DNS server.
// It's shared by every outgoing request of a web crawler, so it's used from
// many goroutines at once, nearly always for hosts it has already cached.
type Resolver struct {
	mu     sync.RWMutex
	cache  map[string]string
	lookup func(host string) (string, error) // asks upstream; slow
}

func NewResolver(lookup func(host string) (string, error)) *Resolver {
	return &Resolver{cache: map[string]string{}, lookup: lookup}
}

// Resolve returns host's address: from the cache if it's there, otherwise
// from upstream, caching the answer.
func (r *Resolver) Resolve(host string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if addr, ok := r.cache[host]; ok {
		return addr, nil
	}

	// Not cached: take the write lock to add it.
	r.mu.Lock()
	defer r.mu.Unlock()
	addr, err := r.lookup(host)
	if err != nil {
		return "", err
	}
	r.cache[host] = addr
	return addr, nil
}
