package main

import (
	"fmt"
	"time"
)

// produce sends vals on a new channel, waiting gap before each one, and
// closes the channel after the last.
func produce(gap time.Duration, vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			time.Sleep(gap)
			ch <- v
		}
	}()
	return ch
}

// mergeAll receives from a and b until both are closed, and returns every
// value it received.
func mergeAll(a, b <-chan int) []int {
	var out []int
	closed := 0
	for closed < 2 {
		select {
		case v, ok := <-a:
			if !ok {
				closed++
				continue
			}
			out = append(out, v)
		case v, ok := <-b:
			if !ok {
				closed++
				continue
			}
			out = append(out, v)
		}
	}
	return out
}

func run() []int {
	fast := produce(time.Millisecond, 1, 2, 3)
	slow := produce(100*time.Millisecond, 10, 20)
	return mergeAll(fast, slow)
}

func main() {
	fmt.Println(run())
}
