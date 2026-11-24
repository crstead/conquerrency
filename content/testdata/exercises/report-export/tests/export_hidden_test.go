package reports

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type result struct {
	pdf []byte
	err error
	at  time.Duration
}

// exportAll runs n concurrent exports of month and returns their results.
func exportAll(e *Exporter, month string, n int) []result {
	start := time.Now()
	rs := make([]result, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			pdf, err := e.Export(month)
			rs[i] = result{pdf, err, time.Since(start)}
		})
	}
	wg.Wait()
	return rs
}

func TestPanicReachesEveryCaller(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var renders atomic.Int32
		e := NewExporter(func(month string) ([]byte, error) {
			renders.Add(1)
			time.Sleep(3 * time.Second)
			panic("chart: negative bar height")
		})
		for i, r := range exportAll(e, "2026-10", 6) {
			if !errors.Is(r.err, ErrRenderFailed) || r.pdf != nil || r.at != 3*time.Second {
				t.Errorf("export %d of 6, render panics at 3s: got %q, %v at %v; want an error wrapping ErrRenderFailed at 3s", i+1, r.pdf, r.err, r.at)
			}
		}
		if n := renders.Load(); n != 1 {
			t.Errorf("6 concurrent exports rendered %d times, want once", n)
		}
	})
}

func TestRendersAgainAfterAPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var renders atomic.Int32
		e := NewExporter(func(month string) ([]byte, error) {
			time.Sleep(3 * time.Second)
			if renders.Add(1) == 1 {
				panic("chart: negative bar height")
			}
			return []byte("%PDF sales " + month), nil
		})
		exportAll(e, "2026-10", 3)
		time.Sleep(time.Hour) // the sales data is corrected
		for i, r := range exportAll(e, "2026-10", 3) {
			if string(r.pdf) != "%PDF sales 2026-10" || r.err != nil || r.at != 3*time.Second {
				t.Errorf("export %d of 3, an hour after a render panicked: got %q, %v at %v; want the report from a new render at 3s", i+1, r.pdf, r.err, r.at)
			}
		}
		if n := renders.Load(); n != 2 {
			t.Errorf("two rounds of exports rendered %d times, want 2", n)
		}
	})
}

func TestAnErrorIsSharedAsItIs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errNoData := errors.New("no sales data for 2026-11 yet")
		var renders atomic.Int32
		e := NewExporter(func(month string) ([]byte, error) {
			renders.Add(1)
			time.Sleep(time.Second)
			return nil, errNoData
		})
		for i, r := range exportAll(e, "2026-11", 4) {
			if r.err != errNoData || r.pdf != nil {
				t.Errorf("export %d of 4: got %q, %v; want render's error %v as it is", i+1, r.pdf, r.err, errNoData)
			}
		}
		exportAll(e, "2026-11", 1)
		if n := renders.Load(); n != 2 {
			t.Errorf("4 concurrent exports and then one more rendered %d times, want 2", n)
		}
	})
}

func TestNothingIsKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var renders atomic.Int32
		e := NewExporter(func(month string) ([]byte, error) {
			n := renders.Add(1)
			time.Sleep(time.Second)
			return fmt.Appendf(nil, "render %d", n), nil
		})
		for round := 1; round <= 3; round++ {
			got := exportAll(e, "2026-09", 2)
			want := fmt.Sprintf("render %d", round)
			if string(got[0].pdf) != want || string(got[1].pdf) != want {
				t.Errorf("round %d of 2 concurrent exports, after the earlier rounds finished: got %q and %q; want both %q", round, got[0].pdf, got[1].pdf, want)
			}
		}
	})
}

func TestMonthsDontWaitForEachOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := NewExporter(func(month string) ([]byte, error) {
			time.Sleep(3 * time.Second)
			if month == "2026-08" {
				panic("chart: empty series")
			}
			return []byte("%PDF sales " + month), nil
		})
		start := time.Now()
		var wg sync.WaitGroup
		for _, month := range []string{"2026-07", "2026-08", "2026-09"} {
			for range 2 {
				wg.Go(func() {
					e.Export(month)
					if d := time.Since(start); d != 3*time.Second {
						t.Errorf("Export(%q) returned at %v, want 3s: each month renders at the same time as the others", month, d)
					}
				})
			}
		}
		wg.Wait()
	})
}
