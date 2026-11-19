package main

import (
	"errors"
	"fmt"
	"runtime"
	"time"
)

var errTimeout = errors.New("lookup timed out")

// backend answers lookups. While it's down, a lookup waits until it's back.
type backend struct {
	up chan struct{} // closed once the backend is up
}

func (b *backend) get(key int) int {
	<-b.up
	return key * 10
}

// lookup asks the backend, giving up after a millisecond.
func lookup(b *backend, key int) (int, error) {
	ch := make(chan int)
	go func() { ch <- b.get(key) }()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(time.Millisecond):
		return 0, errTimeout
	}
}

func run() (failed, goroutines int) {
	b := &backend{up: make(chan struct{})}
	for key := range 100 { // the backend is down for all of these
		if _, err := lookup(b, key); err != nil {
			failed++
		}
	}
	close(b.up)                       // the backend is back
	time.Sleep(10 * time.Millisecond) // give it time to answer

	// Each timed-out lookup has returned, so nothing refers to its channel
	// any more: the garbage collector cleans up whatever is left.
	runtime.GC()
	return failed, runtime.NumGoroutine()
}

func main() {
	fmt.Println(run())
}
