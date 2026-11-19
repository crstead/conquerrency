package pipeline

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// recv receives from ch, failing the test if nothing comes within a
// (fake) minute.
func recv(t *testing.T, ch <-chan int, stage, what string) (int, bool) {
	t.Helper()
	select {
	case v, ok := <-ch:
		return v, ok
	case <-time.After(time.Minute):
		t.Fatalf("nothing on %s's output while waiting for %s", stage, what)
		return 0, false
	}
}

// drain receives everything from ch until it is closed.
func drain(t *testing.T, ch <-chan int, stage string) []int {
	t.Helper()
	var got []int
	for {
		v, ok := recv(t, ch, stage, "more values or the close")
		if !ok {
			return got
		}
		got = append(got, v)
	}
}

func output(t *testing.T, ch <-chan int, stage string) <-chan int {
	t.Helper()
	if ch == nil {
		t.Fatalf("%s returned a nil channel", stage)
	}
	if c := cap(ch); c != 0 {
		t.Fatalf("%s's output has a buffer of %d: make it unbuffered", stage, c)
	}
	return ch
}

// sum runs Sum, failing the test if it doesn't return within a (fake) minute.
func sum(t *testing.T, ctx context.Context, in <-chan int) (int, error) {
	t.Helper()
	type result struct {
		n   int
		err error
	}
	res := make(chan result, 1)
	go func() {
		n, err := Sum(ctx, in)
		res <- result{n, err}
	}()
	select {
	case r := <-res:
		return r.n, r.err
	case <-time.After(time.Minute):
		t.Fatal("Sum never returned: it returns when its input is closed, or when ctx is done")
		return 0, nil
	}
}

// expectClosed checks, once every goroutine has settled, that ch is
// closed and sends nothing more.
func expectClosed(t *testing.T, ch <-chan int, stage string) {
	t.Helper()
	synctest.Wait()
	select {
	case v, ok := <-ch:
		if ok {
			t.Errorf("%s sent %d after ctx was cancelled: stop sending once ctx is done", stage, v)
		}
	default:
		t.Errorf("%s's output wasn't closed after ctx was cancelled while it waited to send: select on ctx.Done() too, and close the output on the way out", stage)
	}
}

func TestSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		out := output(t, Source(t.Context(), []int{3, 1, 2}), "Source")
		if got := drain(t, out, "Source"); !slices.Equal(got, []int{3, 1, 2}) {
			t.Errorf("Source sent %v, want [3 1 2] then close", got)
		}
		if got := drain(t, output(t, Source(t.Context(), nil), "Source"), "Source"); len(got) != 0 {
			t.Errorf("Source with no numbers sent %v, want just the close", got)
		}
	})
}

func TestSquare(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := make(chan int)
		out := output(t, Square(t.Context(), in), "Square")
		go func() {
			defer close(in)
			for _, v := range []int{2, -3, 0, 4} {
				in <- v
			}
		}()
		if got := drain(t, out, "Square"); !slices.Equal(got, []int{4, 9, 0, 16}) {
			t.Errorf("Square of 2, -3, 0, 4 then close sent %v, want [4 9 0 16] then close", got)
		}
	})
}

func TestSumOfSquares(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		n, err := sum(t, ctx, Square(ctx, Source(ctx, []int{1, 2, 3, 4})))
		if n != 30 || err != nil {
			t.Errorf("Sum(Square(Source(1, 2, 3, 4))) = %d, %v; want 30, nil", n, err)
		}
		n, err = sum(t, ctx, Square(ctx, Source(ctx, nil)))
		if n != 0 || err != nil {
			t.Errorf("the pipeline over no numbers gave %d, %v; want 0, nil", n, err)
		}
	})
}

func TestSourceStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		out := output(t, Source(ctx, []int{1, 2, 3, 4, 5}), "Source")
		if v, ok := recv(t, out, "Source", "the first value"); !ok || v != 1 {
			t.Fatalf("Source's first value was %d, %v; want 1, true", v, ok)
		}
		synctest.Wait() // Source is now waiting to send 2, and nobody reads
		cancel()
		expectClosed(t, out, "Source")
	})
}

func TestSquareStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		in := make(chan int)
		defer close(in)
		out := output(t, Square(ctx, in), "Square")
		select {
		case in <- 3:
		case <-time.After(time.Minute):
			t.Fatal("Square didn't receive from its input")
		}
		synctest.Wait() // Square is now waiting to send 9, and nobody reads
		cancel()
		expectClosed(t, out, "Square")
	})
}

func TestPipelineStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		nums := make([]int, 1000)
		for i := range nums {
			nums[i] = i
		}
		out := output(t, Square(ctx, Source(ctx, nums)), "Square")
		for i := range 3 {
			if v, ok := recv(t, out, "Square", "a value"); !ok || v != i*i {
				t.Fatalf("Square(Source(0, 1, 2, …)) sent %d, %v; want %d, true", v, ok, i*i)
			}
		}
		synctest.Wait()
		cancel()
		expectClosed(t, out, "Square(Source(…))")
	})
}

func TestSumStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		in := make(chan int) // never closed
		go func() {
			in <- 7
			in <- 8
		}()
		start := time.Now()
		n, err := sum(t, ctx, in)
		if !errors.Is(err, context.DeadlineExceeded) || n != 0 {
			t.Errorf("Sum on a channel that's never closed, with ctx timing out, returned %d, %v; want 0, context.DeadlineExceeded", n, err)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("ctx timed out at 5s, but Sum returned at %v", d)
		}
	})
}
