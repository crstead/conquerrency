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
	// A read lock can't be upgraded: Lock waits until every reader has
	// unlocked, including this goroutine. So release it before anything
	// else.
	r.mu.RLock()
	addr, ok := r.cache[host]
	r.mu.RUnlock()
	if ok {
		return addr, nil
	}

	// No lock is held across the slow upstream call, so Resolves of
	// cached hosts carry on meanwhile. Two goroutines missing on the same
	// host may both ask upstream; they get the same answer.
	addr, err := r.lookup(host)
	if err != nil {
		return "", err
	}
	r.mu.Lock()
	r.cache[host] = addr
	r.mu.Unlock()
	return addr, nil
}
