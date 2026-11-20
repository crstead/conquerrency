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

// Drops the write lock and fills the cache under the read lock: no
// deadlock, but several readers can be writing the map at once.
func (r *Resolver) Resolve(host string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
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
