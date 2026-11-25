package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Callers that arrive while the first fetch is running wait for it inside
// Do, and all get its error; the API is called once.
func TestConcurrentCallersShareOneFetch(t *testing.T) {
	var calls atomic.Int32
	started := make(chan struct{}, 100)
	release := make(chan struct{})
	down := errors.New("down")
	cal := &Calendar{fetch: func() ([]string, error) {
		calls.Add(1)
		started <- struct{}{}
		<-release
		return nil, down
	}}
	var failed atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := cal.IsHoliday("2026-12-25"); err == down {
				failed.Add(1)
			}
		})
	}
	<-started
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if calls.Load() != 1 || failed.Load() != 20 {
		t.Errorf("%d fetches, %d callers got the error; want 1 fetch, 20 errors", calls.Load(), failed.Load())
	}
}

// The failed fetch is never retried, however many later calls there are.
func TestErrorIsCachedForever(t *testing.T) {
	api := &calendarAPI{}
	cal := &Calendar{fetch: api.holidays}
	for range 10 {
		if _, err := cal.IsHoliday("2026-12-25"); err == nil {
			t.Fatal("IsHoliday succeeded after the first fetch failed")
		}
	}
	if n := api.calls.Load(); n != 1 {
		t.Errorf("calendar API called %d times, want 1", n)
	}
}

// sync.OnceValues caches the error along with the value, so it doesn't
// retry either.
func TestOnceValuesCachesTheError(t *testing.T) {
	api := &calendarAPI{}
	get := sync.OnceValues(api.holidays)
	_, err1 := get()
	_, err2 := get()
	if err1 == nil || err2 == nil || api.calls.Load() != 1 {
		t.Errorf("OnceValues: errors %v, %v after %d calls; want the first error twice after 1 call", err1, err2, api.calls.Load())
	}
}

// The fix: a mutex held across the fetch, and a flag set only on success.
type retryCalendar struct {
	fetch  func() ([]string, error)
	mu     sync.Mutex
	loaded bool
	days   map[string]bool
}

func (c *retryCalendar) IsHoliday(date string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.loaded {
		list, err := c.fetch()
		if err != nil {
			return false, err
		}
		c.days = map[string]bool{}
		for _, d := range list {
			c.days[d] = true
		}
		c.loaded = true
	}
	return c.days[date], nil
}

func TestMutexAndFlagRetry(t *testing.T) {
	api := &calendarAPI{}
	cal := &retryCalendar{fetch: api.holidays}
	if _, err := cal.IsHoliday("2026-12-24"); err == nil {
		t.Fatal("first call succeeded; the API is down for it")
	}
	if ok, err := cal.IsHoliday("2026-12-25"); !ok || err != nil {
		t.Errorf("retry = %v, %v, want true, nil", ok, err)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if ok, err := cal.IsHoliday("2026-12-28"); !ok || err != nil {
				t.Errorf("IsHoliday(2026-12-28) = %v, %v, want true, nil", ok, err)
			}
		})
	}
	wg.Wait()
	if n := api.calls.Load(); n != 2 {
		t.Errorf("calendar API called %d times, want 2 (one failure, one success)", n)
	}
}
