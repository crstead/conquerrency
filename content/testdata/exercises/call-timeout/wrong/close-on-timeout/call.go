package timeout

import (
	"errors"
	"time"
)

var ErrTimeout = errors.New("timed out")

// Closing doesn't release the sender: its later send panics with "send on
// closed channel".
func Call(f func() int, d time.Duration) (int, error) {
	ch := make(chan int)
	go func() {
		ch <- f()
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(d):
		close(ch)
		return 0, ErrTimeout
	}
}
