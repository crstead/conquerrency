package feed

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// slowly sends vals on a new channel, one per second, then closes it.
func slowly(vals ...int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			time.Sleep(time.Second)
			ch <- v
		}
	}()
	return ch
}

func TestMergeGetsEverything(t *testing.T) {
	// synctest runs time.Sleep on a fake clock, so this takes no real time,
	// and reports a deadlock immediately instead of hanging.
	synctest.Test(t, func(t *testing.T) {
		quick := make(chan int, 3)
		quick <- 1
		quick <- 2
		quick <- 3
		close(quick)

		var got []int
		for v := range Merge(quick, slowly(10, 20)) {
			got = append(got, v)
		}
		slices.Sort(got)
		if want := []int{1, 2, 3, 10, 20}; !slices.Equal(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}
