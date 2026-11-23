package feed

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// closedWith returns a closed channel that already holds vals.
func closedWith(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

// every sends vals on a new channel, one per gap, then closes it.
func every(gap time.Duration, vals ...int) <-chan int {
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

func collect(ch <-chan int) []int {
	var got []int
	for v := range ch {
		got = append(got, v)
	}
	return got
}

func TestMergeWaitsForTheSecondInput(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := collect(Merge(every(time.Second, 10, 20, 30), closedWith(1)))
		slices.Sort(got)
		if want := []int{1, 10, 20, 30}; !slices.Equal(got, want) {
			t.Errorf("merged values (sorted) = %v, want %v", got, want)
		}
	})
}

func TestMergeKeepsEachInputsOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		got := collect(Merge(every(2*time.Second, 1, 2, 3, 4), every(3*time.Second, 10, 20, 30)))
		var fromA, fromB []int
		for _, v := range got {
			if v < 10 {
				fromA = append(fromA, v)
			} else {
				fromB = append(fromB, v)
			}
		}
		if !slices.Equal(fromA, []int{1, 2, 3, 4}) || !slices.Equal(fromB, []int{10, 20, 30}) {
			t.Errorf("got %v: want 1 2 3 4 and 10 20 30, each in order", got)
		}
	})
}

func TestMergeBothEmpty(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if got := collect(Merge(closedWith(), closedWith())); len(got) != 0 {
			t.Errorf("got %v from two empty inputs, want nothing", got)
		}
	})
}

// After a closes, Merge must block on b rather than keep going round its
// loop. synctest.Wait returns only once every goroutine in the bubble is
// blocked, so it never returns while Merge's goroutine is busy (the test
// then hits the timeout).
func TestMergeBlocksWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := make(chan int)
		out := Merge(closedWith(), b)
		synctest.Wait()
		b <- 7
		if v := <-out; v != 7 {
			t.Fatalf("first value out = %d, want 7", v)
		}
		close(b)
		if v, ok := <-out; ok {
			t.Fatalf("received %d after both inputs were closed, want the output closed", v)
		}
	})
}
