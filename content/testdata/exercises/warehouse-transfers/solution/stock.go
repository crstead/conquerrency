package stock

import (
	"errors"
	"maps"
	"sync"
)

var (
	ErrShort   = errors.New("stock: not enough at the warehouse")
	ErrUnknown = errors.New("stock: no such warehouse")
)

// Stock is how many sofas each warehouse holds.
//
// A move changes two levels, and a report must never see one changed
// without the other. Atomics can make each level's update indivisible, but
// not the pair, so the levels are kept under one mutex.
type Stock struct {
	mu     sync.Mutex
	levels map[string]int64 // keys fixed by New
}

// New returns the stock with the given level at each warehouse.
func New(levels map[string]int64) *Stock {
	return &Stock{levels: maps.Clone(levels)}
}

// Move takes n sofas from one warehouse and adds them to another.
func (s *Stock) Move(from, to string, n int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	have, ok := s.levels[from]
	if _, ok2 := s.levels[to]; !ok || !ok2 {
		return ErrUnknown
	}
	if have < n {
		return ErrShort
	}
	s.levels[from] -= n
	s.levels[to] += n
	return nil
}

// Level returns how many sofas one warehouse holds.
func (s *Stock) Level(site string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.levels[site]
}

// Report returns the level at every warehouse.
func (s *Stock) Report() map[string]int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.levels)
}
