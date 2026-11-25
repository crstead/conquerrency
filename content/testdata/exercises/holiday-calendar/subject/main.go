package main

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

// A Calendar tells the payroll run which days are public holidays. It
// fetches the year's holidays from the calendar API the first time it's
// asked.
type Calendar struct {
	fetch func() ([]string, error)

	once sync.Once
	days map[string]bool
	err  error
}

func (c *Calendar) IsHoliday(date string) (bool, error) {
	c.once.Do(func() {
		list, err := c.fetch()
		if err != nil {
			c.err = err
			return
		}
		c.days = map[string]bool{}
		for _, d := range list {
			c.days[d] = true
		}
	})
	if c.err != nil {
		return false, c.err
	}
	return c.days[date], nil
}

// calendarAPI stands in for the calendar API. It is down for the first
// request and fine after that.
type calendarAPI struct {
	calls atomic.Int32
}

func (a *calendarAPI) holidays() ([]string, error) {
	if a.calls.Add(1) == 1 {
		return nil, errors.New("calendar api: 503 Service Unavailable")
	}
	return []string{"2026-12-25", "2026-12-28"}, nil
}

func main() {
	api := &calendarAPI{}
	cal := &Calendar{fetch: api.holidays}

	// Four payroll workers start at once.
	var failed atomic.Int32
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := cal.IsHoliday("2026-12-24"); err != nil {
				failed.Add(1)
			}
		})
	}
	wg.Wait()
	fmt.Printf("workers that failed: %d of 4\n", failed.Load())

	// The API is back. The payroll run retries.
	for _, d := range []string{"2026-12-25", "2026-12-28"} {
		ok, err := cal.IsHoliday(d)
		fmt.Printf("%s holiday: %v, error: %v\n", d, ok, err)
	}
	fmt.Println("calendar API calls:", api.calls.Load())
}
