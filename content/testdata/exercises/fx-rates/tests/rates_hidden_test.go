package fx

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var errDown = errors.New("rates provider unavailable")

func TestOutageIsNotRemembered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			time.Sleep(200 * time.Millisecond)
			if fetches.Add(1) == 1 {
				return 0, errDown
			}
			return 1.08, nil
		})
		if _, err := r.Rate("EUR/USD"); !errors.Is(err, errDown) {
			t.Fatalf("first Rate during the outage: err = %v, want %v", err, errDown)
		}
		time.Sleep(time.Minute)
		rate, err := r.Rate("EUR/USD")
		if rate != 1.08 || err != nil {
			t.Errorf("Rate a minute after a failed fetch, provider back up: got %v, %v; want 1.08, nil", rate, err)
		}
		if n := fetches.Load(); n != 2 {
			t.Errorf("two lookups one after the other called fetch %d times, want 2", n)
		}
	})
}

func TestRatesMove(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			time.Sleep(200 * time.Millisecond)
			n := fetches.Add(1)
			return 1 + float64(n)/100, nil
		})
		for i, want := range []float64{1.01, 1.02, 1.03} {
			rate, err := r.Rate("EUR/USD")
			if rate != want || err != nil {
				t.Errorf("lookup %d, after the earlier ones finished: got %v, %v; want %v, nil (a fresh fetch)", i+1, rate, err, want)
			}
			time.Sleep(time.Second)
		}
	})
}

func TestConcurrentLookupsShareOneFetch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches, wrong, late atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			fetches.Add(1)
			time.Sleep(200 * time.Millisecond)
			return 1.08, nil
		})
		start := time.Now()
		var wg sync.WaitGroup
		for range 20 {
			wg.Go(func() {
				rate, err := r.Rate("EUR/USD")
				if rate != 1.08 || err != nil {
					wrong.Add(1)
				}
				if time.Since(start) != 200*time.Millisecond {
					late.Add(1)
				}
			})
		}
		wg.Wait()
		if n := fetches.Load(); n != 1 {
			t.Errorf("20 concurrent lookups called fetch %d times, want once", n)
		}
		if n := wrong.Load(); n > 0 {
			t.Errorf("%d of 20 concurrent lookups didn't get the shared rate 1.08", n)
		}
		if n := late.Load(); n > 0 {
			t.Errorf("%d of 20 concurrent lookups didn't return when the shared 200ms fetch finished", n)
		}
	})
}

func TestTheErrorIsSharedToo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches, wrong atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			fetches.Add(1)
			time.Sleep(200 * time.Millisecond)
			return 0, errDown
		})
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				if _, err := r.Rate("GBP/JPY"); !errors.Is(err, errDown) {
					wrong.Add(1)
				}
			})
		}
		wg.Wait()
		if n := fetches.Load(); n != 1 {
			t.Errorf("10 concurrent lookups of a failing pair called fetch %d times, want once", n)
		}
		if n := wrong.Load(); n > 0 {
			t.Errorf("%d of 10 concurrent lookups didn't get the shared fetch's error", n)
		}
	})
}

func TestLateLookupJoinsTheFetchInFlight(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var fetches atomic.Int32
		r := NewRates(func(pair string) (float64, error) {
			fetches.Add(1)
			time.Sleep(time.Second)
			return 1.08, nil
		})
		start := time.Now()
		go r.Rate("EUR/USD")
		time.Sleep(600 * time.Millisecond)
		rate, err := r.Rate("EUR/USD")
		if rate != 1.08 || err != nil || time.Since(start) != time.Second || fetches.Load() != 1 {
			t.Errorf("a lookup at 0.6s, during a 1s fetch: got %v, %v at %v with %d fetches; want 1.08, nil at 1s, sharing the one fetch",
				rate, err, time.Since(start), fetches.Load())
		}
		synctest.Wait()
	})
}

func TestPairsDontWaitForEachOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := NewRates(func(pair string) (float64, error) {
			time.Sleep(time.Second)
			return float64(len(pair)), nil
		})
		start := time.Now()
		var wg sync.WaitGroup
		for _, pair := range []string{"EUR/USD", "GBP/USD", "USD/JPY", "EUR/CHF"} {
			for range 3 {
				wg.Go(func() {
					r.Rate(pair)
					if d := time.Since(start); d != time.Second {
						t.Errorf("Rate(%q) returned at %v, want 1s: each pair's fetch runs at the same time as the others", pair, d)
					}
				})
			}
		}
		wg.Wait()
	})
}
