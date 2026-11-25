package stock

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

var sites = []string{"leeds", "bristol", "glasgow"}

func total(r map[string]int64) int64 {
	var n int64
	for _, l := range r {
		n += l
	}
	return n
}

// Lorries move sofas around all day while the stock check runs.
func TestReportAlwaysAddsUp(t *testing.T) {
	s := New(map[string]int64{"leeds": 300, "bristol": 300, "glasgow": 300})
	var done atomic.Bool
	var wrong, reports int
	var wg sync.WaitGroup
	wg.Go(func() { // the stock check
		for !done.Load() {
			r := s.Report()
			reports++
			if len(r) != 3 || total(r) != 900 {
				wrong++
			}
		}
	})
	var lorries sync.WaitGroup
	for l := range 4 {
		lorries.Go(func() {
			for i := range 3000 {
				from, to := sites[(l+i)%3], sites[(l+i+1)%3]
				s.Move(from, to, int64(1+i%3))
			}
		})
	}
	lorries.Wait()
	done.Store(true)
	wg.Wait()
	if wrong > 0 {
		t.Errorf("%d of %d reports didn't add up to the 900 sofas in stock", wrong, reports)
	}
	if r := s.Report(); total(r) != 900 {
		t.Errorf("after the moves Report = %v, which adds up to %d, want 900", r, total(r))
	}
}

func TestEveryMoveIsKept(t *testing.T) {
	s := New(map[string]int64{"leeds": 4000, "bristol": 0, "glasgow": 0})
	var failed atomic.Int64
	var wg sync.WaitGroup
	for l := range 4 {
		wg.Go(func() {
			to := sites[1+l%2]
			for range 1000 {
				if s.Move("leeds", to, 1) != nil {
					failed.Add(1)
				}
			}
		})
	}
	wg.Wait()
	if failed.Load() != 0 {
		t.Fatalf("%d moves failed, want none: there was enough stock for all of them", failed.Load())
	}
	if r := s.Report(); r["leeds"] != 0 || r["bristol"] != 2000 || r["glasgow"] != 2000 {
		t.Errorf("after 4000 moves of 1 from leeds, half to bristol and half to glasgow, Report = %v; want leeds 0, bristol 2000, glasgow 2000", r)
	}
}

func TestNeverBelowZero(t *testing.T) {
	s := New(map[string]int64{"leeds": 50, "bristol": 0, "glasgow": 0})
	var moved atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 20 {
				err := s.Move("leeds", "bristol", 1)
				switch {
				case err == nil:
					moved.Add(1)
				case !errors.Is(err, ErrShort):
					t.Errorf("Move = %v, want nil or ErrShort", err)
				}
			}
		})
	}
	wg.Wait()
	if moved.Load() != 50 || s.Level("leeds") != 0 || s.Level("bristol") != 50 {
		t.Errorf("%d of 160 moves of 1 from 50 sofas succeeded, leaving leeds %d and bristol %d; want 50, 0 and 50",
			moved.Load(), s.Level("leeds"), s.Level("bristol"))
	}
}

func TestFailedMovesChangeNothing(t *testing.T) {
	s := New(map[string]int64{"leeds": 3, "bristol": 1})
	if err := s.Move("leeds", "bristol", 4); !errors.Is(err, ErrShort) {
		t.Errorf("Move 4 from 3 = %v, want ErrShort", err)
	}
	if err := s.Move("leeds", "cardiff", 1); !errors.Is(err, ErrUnknown) {
		t.Errorf("Move to cardiff = %v, want ErrUnknown", err)
	}
	if err := s.Move("cardiff", "leeds", 1); !errors.Is(err, ErrUnknown) {
		t.Errorf("Move from cardiff = %v, want ErrUnknown", err)
	}
	if err := s.Move("bristol", "leeds", 1); err != nil {
		t.Errorf("Move 1 from bristol = %v, want nil", err)
	}
	if r := s.Report(); len(r) != 2 || r["leeds"] != 4 || r["bristol"] != 0 {
		t.Errorf("Report = %v, want leeds 4 and bristol 0 only", r)
	}
}

func TestNewCopiesLevels(t *testing.T) {
	levels := map[string]int64{"leeds": 5}
	s := New(levels)
	levels["leeds"] = 99
	levels["cardiff"] = 1
	if r := s.Report(); len(r) != 1 || r["leeds"] != 5 {
		t.Errorf("changing the map given to New changed the stock: Report = %v", r)
	}
}
