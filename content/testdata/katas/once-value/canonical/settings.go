// Package settings loads settings once, on first use.
package settings

import "sync"

// Store loads its settings on first use and keeps the result, error
// included. It is safe for concurrent use.
type Store struct {
	load func() (map[string]string, error)
}

// New returns a Store that will call read, then parse, on the first call
// of Settings. It doesn't call read itself.
func New(read func() ([]byte, error)) *Store {
	return &Store{load: sync.OnceValues(func() (map[string]string, error) {
		data, err := read()
		if err != nil {
			return nil, err
		}
		return parse(data)
	})}
}

// Settings returns the parsed settings, reading and parsing them the first
// time. Every call returns the same map and error.
func (s *Store) Settings() (map[string]string, error) {
	return s.load()
}
