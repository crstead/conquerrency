package stock

import (
	"errors"
	"sync/atomic"
)

var (
	ErrShort   = errors.New("stock: not enough at the warehouse")
	ErrUnknown = errors.New("stock: no such warehouse")
)

// Stock is how many sofas each warehouse holds.
type Stock struct {
	levels map[string]*atomic.Int64 // fixed by New; only the counts change
}

// New returns the stock with the given level at each warehouse.
func New(levels map[string]int64) *Stock {
	s := &Stock{levels: make(map[string]*atomic.Int64, len(levels))}
	for site, n := range levels {
		s.levels[site] = new(atomic.Int64)
		s.levels[site].Store(n)
	}
	return s
}

// Move takes n sofas from one warehouse and adds them to another.
func (s *Stock) Move(from, to string, n int64) error {
	src, dst := s.levels[from], s.levels[to]
	if src == nil || dst == nil {
		return ErrUnknown
	}
	for {
		have := src.Load()
		if have < n {
			return ErrShort
		}
		if src.CompareAndSwap(have, have-n) {
			break
		}
	}
	dst.Add(n)
	return nil
}

// Level returns how many sofas one warehouse holds.
func (s *Stock) Level(site string) int64 {
	if l := s.levels[site]; l != nil {
		return l.Load()
	}
	return 0
}

// Report returns the level at every warehouse.
func (s *Stock) Report() map[string]int64 {
	out := make(map[string]int64, len(s.levels))
	for site, l := range s.levels {
		out[site] = l.Load()
	}
	return out
}
