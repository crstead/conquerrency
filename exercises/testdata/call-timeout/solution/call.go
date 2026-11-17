package timeout

import (
	"errors"
	"time"
)

// ErrTimeout is returned by Call when f takes longer than the deadline.
var ErrTimeout = errors.New("timed out")

// Call runs f and returns its result, or ErrTimeout as soon as d has passed
// without one. f may still be running when Call gives up; once f finishes,
// nothing Call started may be left behind.
func Call(f func() int, d time.Duration) (int, error) {
	// Room for the one result: if Call has already given up, the send still
	// completes and the goroutine exits.
	ch := make(chan int, 1)
	go func() {
		ch <- f()
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		return 0, ErrTimeout
	}
}
