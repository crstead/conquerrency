package spool

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// printer runs one printer: it takes jobs until Next returns false, then
// sends what it printed on done.
func printer(s *Spooler, done chan<- []int) {
	var printed []int
	for {
		j, ok := s.Next()
		if !ok {
			done <- printed
			return
		}
		printed = append(printed, j.ID)
	}
}

// Four idle printers wait for work; at closing time all four stop. (A
// printer left waiting for ever, with nothing that could wake it, shows up
// as a deadlock of the test bubble.)
func TestCloseStopsIdlePrinters(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		done := make(chan []int)
		for range 4 {
			go printer(s, done)
		}
		time.Sleep(time.Hour)
		closed := time.Now()
		s.Close()
		for range 4 {
			<-done
			if took := time.Since(closed); took != 0 {
				t.Errorf("a printer stopped %v after Close, want at once", took)
			}
		}
	})
}

// Jobs still queued at Close are printed, once each, before the printers
// stop.
func TestCloseFinishesQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		for i := range 10 {
			s.Submit(Job{ID: i + 1, Owner: "finance", Doc: fmt.Sprintf("invoice-%d.pdf", i+1)})
		}
		s.Close()
		if err := s.Submit(Job{ID: 11}); !errors.Is(err, ErrClosed) {
			t.Errorf("Submit after Close = %v, want ErrClosed", err)
		}
		done := make(chan []int)
		for range 3 {
			go printer(s, done)
		}
		var all []int
		for range 3 {
			all = append(all, <-done...)
		}
		slices.Sort(all)
		if want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}; !slices.Equal(all, want) {
			t.Errorf("printed %v, want %v", all, want)
		}
	})
}

// Printers waiting when Close is called and printers that call Next only
// afterwards all stop.
func TestLatePrinterStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		done := make(chan []int)
		go printer(s, done)
		go printer(s, done)
		time.Sleep(time.Minute)
		s.Close()
		<-done
		<-done
		if j, ok := s.Next(); ok {
			t.Errorf("Next after Close on an empty queue = %v, true; want false", j)
		}
	})
}

// A job submitted while printers wait goes to one of them at once.
func TestSubmitWakesAPrinter(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := New()
		got := make(chan time.Time)
		for range 3 {
			go func() {
				if _, ok := s.Next(); ok {
					got <- time.Now()
				}
			}()
		}
		time.Sleep(time.Hour)
		for range 3 {
			submitted := time.Now()
			s.Submit(Job{ID: 1})
			if at := <-got; at != submitted {
				t.Errorf("job printed %v after it was submitted, want at once", at.Sub(submitted))
			}
			time.Sleep(time.Minute)
		}
	})
}

// A busy day on real goroutines: staff submit while printers print, and
// the service shuts down part-way. Every accepted job is printed exactly
// once, in order for each printer, and every printer stops.
func TestBusyOffice(t *testing.T) {
	s := New()
	done := make(chan []int)
	for range 4 {
		go printer(s, done)
	}
	time.Sleep(20 * time.Millisecond) // let the printers start waiting

	var mu sync.Mutex
	var accepted []int
	var staff sync.WaitGroup
	for w := range 8 {
		staff.Go(func() {
			for i := range 200 {
				id := w*1000 + i
				if s.Submit(Job{ID: id}) == nil {
					mu.Lock()
					accepted = append(accepted, id)
					mu.Unlock()
				}
			}
		})
	}
	go func() {
		time.Sleep(time.Millisecond)
		s.Close()
	}()
	staff.Wait()

	var printed []int
	timeout := time.After(2 * time.Second)
	for range 4 {
		select {
		case p := <-done:
			for k := 1; k < len(p); k++ {
				if p[k-1]/1000 == p[k]/1000 && p[k-1] > p[k] {
					t.Errorf("a printer printed job %d before %d, submitted earlier by the same person", p[k-1], p[k])
				}
			}
			printed = append(printed, p...)
		case <-timeout:
			t.Fatal("printers still running 2s after Close")
		}
	}
	slices.Sort(accepted)
	slices.Sort(printed)
	if !slices.Equal(accepted, printed) {
		t.Errorf("%d jobs accepted but %d printed", len(accepted), len(printed))
	}
}
