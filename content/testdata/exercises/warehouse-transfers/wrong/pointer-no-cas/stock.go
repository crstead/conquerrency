package stock

import (
	"errors"
	"maps"
	"sync/atomic"
)

var (
	ErrShort   = errors.New("stock: not enough at the warehouse")
	ErrUnknown = errors.New("stock: no such warehouse")
)

// Stock is how many sofas each warehouse holds. All the levels are in one
// map that is never changed once stored; a move stores a new one.
type Stock struct {
	levels atomic.Pointer[map[string]int64]
}

// New returns the stock with the given level at each warehouse.
func New(levels map[string]int64) *Stock {
	s := &Stock{}
	m := maps.Clone(levels)
	s.levels.Store(&m)
	return s
}

// Move takes n sofas from one warehouse and adds them to another.
func (s *Stock) Move(from, to string, n int64) error {
	m := maps.Clone(*s.levels.Load())
	have, ok := m[from]
	if _, ok2 := m[to]; !ok || !ok2 {
		return ErrUnknown
	}
	if have < n {
		return ErrShort
	}
	m[from] -= n
	m[to] += n
	s.levels.Store(&m)
	return nil
}

// Level returns how many sofas one warehouse holds.
func (s *Stock) Level(site string) int64 {
	return (*s.levels.Load())[site]
}

// Report returns the level at every warehouse.
func (s *Stock) Report() map[string]int64 {
	return maps.Clone(*s.levels.Load())
}
