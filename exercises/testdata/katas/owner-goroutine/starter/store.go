// Package store keeps named counters in a goroutine that owns them.
package store

// Store holds named counters, all starting at 0. Its map is owned by one
// goroutine, which the methods talk to over channels.
type Store struct {
}

// New starts the owner goroutine and returns a Store that talks to it.
func New() *Store {
	return &Store{}
}

// Add adds delta to the counter for key and returns its new value.
func (s *Store) Add(key string, delta int) int {
	return 0
}

// Get returns the value of the counter for key.
func (s *Store) Get(key string) int {
	return 0
}

// Close stops the owner goroutine. The Store isn't used after Close.
func (s *Store) Close() {
}
