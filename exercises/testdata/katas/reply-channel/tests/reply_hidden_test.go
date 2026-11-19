package reply

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type result struct {
	v   int
	err error
}

// call runs Call, failing the test if it doesn't return within a (fake)
// hour.
func call(t *testing.T, ctx context.Context, reqs chan<- Request, n int) (int, error) {
	t.Helper()
	res := make(chan result, 1)
	go func() {
		v, err := Call(ctx, reqs, n)
		res <- result{v, err}
	}()
	select {
	case r := <-res:
		return r.v, r.err
	case <-time.After(time.Hour):
		t.Fatalf("Call(ctx, reqs, %d) never returned: either the server got stuck (say, sending to a caller that gave up) or Call waited without watching ctx", n)
		return 0, nil
	}
}

// serve starts Serve and returns a function that closes reqs and checks
// that Serve returns.
func serve(t *testing.T, reqs chan Request, f func(int) int) (stop func()) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		Serve(reqs, f)
	}()
	return func() {
		t.Helper()
		close(reqs)
		synctest.Wait()
		select {
		case <-done:
		default:
			t.Error("Serve didn't return after reqs was closed")
		}
	}
}

func square(n int) int { return n * n }

func TestCallGetsTheAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reqs := make(chan Request)
		stop := serve(t, reqs, square)
		for _, n := range []int{3, 0, -4} {
			if v, err := call(t, t.Context(), reqs, n); v != n*n || err != nil {
				t.Errorf("Call for %d with Serve computing squares = %d, %v; want %d, nil", n, v, err, n*n)
			}
		}
		stop()
	})
}

func TestEachCallerGetsItsOwnAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reqs := make(chan Request)
		stop := serve(t, reqs, square)
		var wg sync.WaitGroup
		for n := range 50 {
			wg.Go(func() {
				if v, err := Call(t.Context(), reqs, n); v != n*n || err != nil {
					t.Errorf("with 50 concurrent callers, Call for %d = %d, %v; want %d, nil: each answer must reach the caller that asked", n, v, err, n*n)
				}
			})
		}
		wg.Wait()
		stop()
	})
}

func TestReplyChannelHasRoomForTheAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reqs := make(chan Request)
		res := make(chan result, 2)
		for n := range 2 {
			go func() {
				v, err := Call(t.Context(), reqs, n)
				res <- result{v, err}
			}()
		}
		var got []Request
		for range 2 {
			select {
			case r := <-reqs:
				got = append(got, r)
			case <-time.After(time.Minute):
				t.Fatal("Call didn't send a Request on reqs")
			}
		}
		for _, r := range got {
			if r.Reply == nil {
				t.Fatalf("Call sent a Request for %d with a nil Reply channel", r.N)
			}
			if c := cap(r.Reply); c != 1 {
				t.Errorf("Call's reply channel has a buffer of %d, want 1: room for exactly the one answer, so the server never waits on a caller that gave up", c)
				break
			}
		}
		if got[0].Reply == got[1].Reply {
			t.Error("two calls sent the same reply channel: make a new one for each call")
		}
		for _, r := range got {
			r.Reply <- r.N + 100
		}
		for range 2 {
			r := <-res
			if r.err != nil || (r.v != 100 && r.v != 101) {
				t.Errorf("Call returned %d, %v after its answer was sent, want the answer and nil", r.v, r.err)
			}
		}
	})
}

func TestServerSurvivesACallerGivingUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reqs := make(chan Request)
		stop := serve(t, reqs, func(n int) int {
			time.Sleep(time.Duration(n) * time.Second)
			return n * n
		})
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		v, err := call(t, ctx, reqs, 3) // takes 3s; the caller gives up at 1s
		if !errors.Is(err, context.DeadlineExceeded) || v != 0 {
			t.Errorf("Call with a 1s timeout, for work taking 3s, = %d, %v; want 0, context.DeadlineExceeded", v, err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("ctx timed out at 1s, but Call returned at %v", d)
		}
		v, err = call(t, t.Context(), reqs, 2)
		if v != 4 || err != nil {
			t.Errorf("Call for 2 after another caller gave up = %d, %v; want 4, nil", v, err)
		}
		if d := time.Since(start); d != 5*time.Second {
			t.Errorf("the abandoned work ended at 3s and the next took 2s, but the next Call returned at %v, want 5s", d)
		}
		stop()
	})
}

func TestCallGivesUpWhileTheServerIsBusy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reqs := make(chan Request)
		var mu sync.Mutex
		var asked []int
		stop := serve(t, reqs, func(n int) int {
			mu.Lock()
			asked = append(asked, n)
			mu.Unlock()
			time.Sleep(time.Duration(n) * time.Second)
			return n * n
		})
		busy := make(chan result, 1)
		go func() {
			v, err := Call(t.Context(), reqs, 5) // keeps the server busy for 5s
			busy <- result{v, err}
		}()
		synctest.Wait()
		start := time.Now()
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		v, err := call(t, ctx, reqs, 1)
		if !errors.Is(err, context.DeadlineExceeded) || v != 0 {
			t.Errorf("Call with a 1s timeout, while the server was busy for 5s, = %d, %v; want 0, context.DeadlineExceeded", v, err)
		}
		if d := time.Since(start); d != time.Second {
			t.Errorf("ctx timed out at 1s while the server was busy, but Call returned at %v: select on ctx.Done() when sending the request, too", d)
		}
		if r := <-busy; r.v != 25 || r.err != nil {
			t.Errorf("Call for 5 = %d, %v; want 25, nil", r.v, r.err)
		}
		stop()
		if !slices.Equal(asked, []int{5}) {
			t.Errorf("the server was asked for %v, want just [5]: a Call that gave up before its request was taken must not send it", asked)
		}
	})
}
