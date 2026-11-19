A `select` with a `default` case never waits. If one of the other cases can proceed right now, it runs that case; otherwise it runs `default` at once. So each `select` in `render` asks "has this backend answered yet?" and takes the answer it gets at that instant.

`render` starts the three fetches and goes straight into its second loop, microseconds later. Each fetch takes about 20ms, so no result is ready and every `select` takes `default`. The program prints `[weather: loading trains: loading news: loading]`, however fast the backends are.

About 20ms later each fetch goroutine tries to send its result on an unbuffered channel. A send on an unbuffered channel proceeds only when a receiver takes it, and `render` has returned, so nothing ever will: each goroutine blocks forever.

Here `main` exits straight after printing, so this isn't visible. In the page server every page view leaves three goroutines behind, each holding its stack and its result, and the count grows until the server is restarted or runs out of memory.

To wait for a limited time, the `select` needs a case that becomes ready when the time is up, in place of `default`. One deadline for the whole page is simplest:

```go
ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
defer cancel()
for i, w := range widgets {
	select {
	case s := <-results[i]:
		lines[i] = s
	case <-ctx.Done():
		lines[i] = w + ": loading"
	}
}
```

`ctx.Done()` is closed at the deadline, and a closed channel stays ready, so every widget still waiting after 100ms shows "loading" at once. A single `time.After` would not do: it delivers one value, so only the first late widget would see it and the next `select` would wait forever.

The results also need a buffer of 1, `make(chan string, 1)`. Then a fetch that answers after the deadline can still complete its send with nobody receiving, and its goroutine finishes. With that, the program prints `[weather: ok trains: ok news: ok]`.

## Answer
It prints `[weather: loading trains: loading news: loading]`.

- A `select` with `default` doesn't wait: it runs `default` at once if no other case is ready.
- `render` checks the results microseconds after starting fetches that take about 20ms, so none has answered and every widget gets "loading".
- Each fetch goroutine then blocks forever sending on its unbuffered channel, since nobody will receive from it; the server leaks three goroutines per page view, and they pile up for as long as it runs.
- Fix: replace `default` with a deadline case, such as `<-ctx.Done()` from one 100ms `context.WithTimeout`, so each `select` waits for the result or the deadline; and give each result channel a buffer of 1 so a late fetch can still send and exit. It then prints `[weather: ok trains: ok news: ok]`.

## Rubric
1. It prints `[weather: loading trains: loading news: loading]`: a `select` with `default` runs `default` at once when no case is ready, and none of the 20ms fetches has answered when the selects run.
2. Each fetch goroutine blocks forever sending on its unbuffered channel, because nobody receives after `render` returns; the server leaks three goroutines per page view.
3. Fix: wait on a deadline case (e.g. `<-ctx.Done()` from a 100ms context) instead of `default`, and give each result channel a buffer of 1 so late fetches can send and finish.
