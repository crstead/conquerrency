The program prints `rate 7.95 (fallback: true) after 2s`: on the real clock the 2s timeout fires before the carrier's 3s answer. The test, which does the same thing in a bubble, never finishes: no fake time passes at all, and it hangs until the test binary's `-timeout` kills it (`panic: test timed out`).

In a bubble the fake clock advances only when **every** goroutine in the bubble is *durably blocked*, meaning blocked on something only another goroutine in the bubble can end: channels made in the bubble, `select` on them, `time.Sleep`, `sync.Cond.Wait`, a bubble's `WaitGroup.Wait`. Network I/O is not on that list, because data can arrive from outside the bubble at any moment.

`httptest.NewServer` is called inside the bubble, so its goroutines belong to it: the accept loop blocked in `Accept` on a real loopback socket, and the connection's goroutine reading the request. On the client side, the HTTP transport's goroutines are waiting on the socket too. The handler (in its `select` on `time.After` and the request context) and `Rate` are durably blocked, but the goroutines in network I/O aren't, so the bubble is never idle and the clock never moves. The 2s timeout that would end everything is never reached. (Without `synctest` the test works but waits 2 real seconds and can only check the timing loosely.)

Tests in a bubble have to avoid real I/O: use an in-memory fake instead. For an HTTP client the simplest is a fake `http.RoundTripper`, whose blocking is ordinary channel and timer waits:

```go
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
	select {
	case <-time.After(3 * time.Second): // the slow carrier
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("5.40\n"))}, nil
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}
})}
```

Now every goroutine is durably blocked, the clock jumps to 2s, the context times out, and the test checks `time.Since(start) == RateTimeout` exactly, at no real cost. For code that needs a `net.Conn`, `net.Pipe` gives an in-memory connection that works in a bubble the same way.

## Answer
The program prints `rate 7.95 (fallback: true) after 2s`; the test hangs, with no fake time passing, until the test binary times out.

- The fake clock only advances when every goroutine in the bubble is durably blocked, and goroutines blocked in network I/O aren't (data could come from outside).
- `httptest.NewServer` started in the bubble puts its accept loop and connection goroutines, and the HTTP transport's, in the bubble, blocked on a real loopback socket; so the bubble is never idle, and the 2s timeout is never reached.
- Fix: no real network in the bubble; give `Rate` an `http.Client` whose `Transport` is a fake `RoundTripper` that waits on `time.After(3s)` or `req.Context().Done()` (or use `net.Pipe` where a connection is needed); then the test takes no real time and can check exactly 2s.

## Rubric
1. The program prints the fallback after 2s; the test hangs with no fake time passing, until the test timeout.
2. In a bubble the fake clock advances only when every goroutine is durably blocked; the `httptest` server's and HTTP transport's goroutines are blocked in network I/O on a real socket, which isn't durable, so the clock never reaches the 2s timeout.
3. Fix: use an in-memory fake in the bubble, such as an `http.Client` with a fake `RoundTripper` waiting on a timer or the request's context (or `net.Pipe`), so everything blocks durably and the test can check exactly 2s.
