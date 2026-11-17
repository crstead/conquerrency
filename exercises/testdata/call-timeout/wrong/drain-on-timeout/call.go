package timeout

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timed out")

// Nothing leaks, but Call now waits for f however long it takes, so the
// deadline means nothing.
func Call(f func() int, d time.Duration) (int, error) {
	ch := make(chan int)
	go func() {
		ch <- f()
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		<-ch
		return 0, ErrTimeout
	}
}
