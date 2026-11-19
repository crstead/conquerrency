// Package reply asks a server goroutine for answers over channels.
package reply

import "context"

// Request asks the server for f(N); the answer is sent on Reply.
type Request struct {
	N     int
	Reply chan int
}

// Serve takes requests from reqs one at a time and sends f(N) on each
// request's Reply. It returns once reqs is closed.
func Serve(reqs <-chan Request, f func(int) int) {
	for r := range reqs {
		r.Reply <- f(r.N) // never blocks: Reply has room for the answer
	}
}

// Call sends a Request for n on reqs, with a new reply channel, and
// returns the answer. If ctx is done first, it returns 0 and ctx.Err().
func Call(ctx context.Context, reqs chan<- Request, n int) (int, error) {
	reply := make(chan int, 1)
	select {
	case reqs <- Request{N: n, Reply: reply}:
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	select {
	case v := <-reply:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
