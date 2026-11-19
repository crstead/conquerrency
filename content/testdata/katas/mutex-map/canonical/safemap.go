// Package safemap is a map that is safe for concurrent use.
package safemap

import "sync"

// Map maps string keys to int values. It is safe for concurrent use.
type Map struct {
	mu sync.Mutex
	m  map[string]int
}

// New returns an empty Map.
func New() *Map {
	return &Map{m: make(map[string]int)}
}

// Get returns the value stored for key and true, or 0 and false if key
// was never set.
func (m *Map) Get(key string) (int, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.m[key]
	return v, ok
}

// Set stores value for key, replacing any earlier value.
func (m *Map) Set(key string, value int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.m[key] = value
}
