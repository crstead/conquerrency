package send

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// sendAsync calls Send in a new goroutine; its result arrives on the
// returned channel.
func sendAsync[T any](ctx context.Context, ch chan<- T, v T) <-chan error {
	res := make(chan error, 1)
	go func() { res <- Send(ctx, ch, v) }()
	return res
}

// returned reports whether Send has returned, and with what.
func returned(res <-chan error) (err error, ok bool) {
	select {
	case err := <-res:
		return err, true
	default:
		return nil, false
	}
}

func TestSendWaitsForAReceiver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ch := make(chan string)
		res := sendAsync(context.Background(), ch, "hello")
		time.Sleep(3 * time.Second)
		synctest.Wait()
		if err, ok := returned(res); ok {
			t.Fatalf("Send returned %v with no receiver and a live context: it should wait for a receiver", err)
		}
		select {
		case v := <-ch:
			if v != "hello" {
				t.Errorf("received %q, want %q", v, "hello")
			}
		case <-time.After(time.Minute):
			t.Fatal("nothing arrived on ch within a minute, though a receiver was waiting and the context was live")
		}
		synctest.Wait()
		if err, ok := returned(res); !ok || err != nil {
			t.Errorf("after the value was received, Send = %v (returned: %v), want nil", err, ok)
		}
	})
}

func TestSendGivesUpWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		ch := make(chan int)
		res := sendAsync(ctx, ch, 1)
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if err, ok := returned(res); ok {
			t.Fatalf("Send returned %v before the context was cancelled, with nobody receiving", err)
		}
		cancel()
		synctest.Wait()
		err, ok := returned(res)
		if !ok {
			t.Error("Send was still blocked after its context was cancelled: wait on ctx.Done() and the send in one select")
			<-ch // free the stuck send
			return
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Send = %v after cancel, want ctx.Err() (context.Canceled)", err)
		}
	})
}

func TestSendGivesUpAtTheDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		ch := make(chan int, 1)
		ch <- 0 // the buffer is full
		start := time.Now()
		res := sendAsync(ctx, ch, 1)
		var err error
		select {
		case err = <-res:
		case <-time.After(time.Minute):
			t.Error("Send on a full buffer didn't return within a minute of its 2s deadline")
			<-ch
			<-ch
			return
		}
		if d := time.Since(start); d != 2*time.Second {
			t.Errorf("Send returned after %v, want 2s: give up as soon as ctx is done", d)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Send = %v, want ctx.Err() (context.DeadlineExceeded)", err)
		}
		if len(ch) != 1 || <-ch != 0 {
			t.Error("the full buffer changed although Send gave up")
		}
	})
}

func TestSendResultTellsTheTruth(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for range 100 {
		ch := make(chan int, 1)
		err := Send(ctx, ch, 7)
		switch {
		case err == nil && len(ch) != 1:
			t.Fatal("with ctx already cancelled and room in the buffer, Send returned nil but didn't send")
		case err != nil && len(ch) != 0:
			t.Fatalf("with ctx already cancelled and room in the buffer, Send returned %v but sent the value anyway", err)
		case err != nil && !errors.Is(err, context.Canceled):
			t.Fatalf("Send = %v, want nil or ctx.Err()", err)
		}
	}
}

// consume ranges over out in a new goroutine; the values arrive on the
// returned channel once out is closed.
func consume(out <-chan int, limit int) <-chan []int {
	res := make(chan []int, 1)
	go func() {
		var got []int
		for v := range out {
			got = append(got, v)
			if len(got) == limit {
				break
			}
		}
		res <- got
	}()
	return res
}

func TestProduceSendsInOrderAndCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		out := make(chan int)
		got := consume(out, 100)
		err := Produce(context.Background(), out, 5)
		if err != nil {
			t.Errorf("Produce = %v, want nil", err)
		}
		select {
		case vals := <-got:
			if want := []int{0, 1, 2, 3, 4}; !slices.Equal(vals, want) {
				t.Errorf("received %v, want %v", vals, want)
			}
		case <-time.After(time.Minute):
			t.Error("the consumer's range never ended: Produce should close out before returning")
			close(out)
		}
	})
}

func TestProduceStopsWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		out := make(chan int)
		res := make(chan error, 1)
		go func() { res <- Produce(ctx, out, 1000) }()
		for want := range 3 {
			select {
			case v, ok := <-out:
				if !ok || v != want {
					t.Fatalf("received %d (open: %v), want %d", v, ok, want)
				}
			case <-time.After(time.Minute):
				t.Fatalf("Produce never sent %d", want)
			}
		}
		// Nobody receives now; cancelling should end Produce.
		cancel()
		synctest.Wait()
		var err error
		select {
		case err = <-res:
		default:
			t.Error("Produce was still blocked after its context was cancelled with nobody receiving")
			for range out {
			}
			return
		}
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Produce = %v after cancel, want ctx.Err() (context.Canceled)", err)
		}
		select {
		case v, ok := <-out:
			if ok {
				t.Errorf("received %d after Produce returned; want out closed", v)
			}
		default:
			t.Error("out was still open after Produce returned on cancellation")
		}
	})
}

func TestSendSelectsWithoutPolling(t *testing.T) {
	selects := 0
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading the package directory: %v", err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", e.Name(), err)
		}
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == "time" {
				t.Errorf("%s imports \"time\": block in a select instead of polling", e.Name())
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectStmt:
				selects++
				var send, dflt bool
				for _, s := range n.Body.List {
					switch s.(*ast.CommClause).Comm.(type) {
					case nil:
						dflt = true
					case *ast.SendStmt:
						send = true
					}
				}
				if send && dflt {
					t.Errorf("%s sends in a select with default: Send should block until the send or ctx.Done() is ready", e.Name())
				}
			}
			return true
		})
	}
	if selects == 0 {
		t.Error("no select: Send should wait on the send and ctx.Done() in one select")
	}
}
