`for r := range ch` only ends when the channel is **closed** and drained. `PingAll` starts one goroutine per host, each of them sends one `Result` and exits, but nothing ever closes `out`. After the last result the caller waits for a next value or a close that can never come, and the program deadlocks.

Only the senders know when there is nothing more to send, and here there are several of them, so no single one can close: the channel must be closed once, after **all** of them have sent.

That is what the `WaitGroup` is for. `wg.Go` adds 1 to the counter before it starts each goroutine and calls `Done` when the goroutine returns, so `wg.Wait` returns exactly when every pinger has sent. Then close:

```go
go func() {
	wg.Wait()
	close(out)
}()
return out
```

The wait and the close must run in their own goroutine. `out` is unbuffered, so each pinger's send completes only when the caller receives, and the caller can't receive until `PingAll` has returned.

Tempting fixes that fail:

- `defer close(out)` in each pinger. The first pinger to finish closes the channel, which ends the caller's range early, and every other pinger then panics: "send on closed channel" if it hasn't sent yet, "close of closed channel" if it has.
- `wg.Wait(); close(out)` in `PingAll` itself, before `return`. Every pinger blocks on its send because nobody can receive yet, so `wg.Wait` never returns: a deadlock.
- The same, but with `make(chan Result, len(hosts))`. Nothing blocks any more and the channel is closed once, but `PingAll` returns only after the slowest ping, so no result is delivered as soon as it's ready.

## Rubric
1. A `range` over a channel ends only when the channel is closed; nothing closes `out`, so the caller blocks forever after the last result.
2. With several senders no single sender can close; close once after `wg.Wait` returns, which is when every pinger has sent (`wg.Go` counts each goroutine in before it starts).
3. The `wg.Wait(); close(out)` must run in a separate goroutine so `PingAll` returns at once: waiting before returning deadlocks on the unbuffered sends (or, with a buffer, delays every result until the slowest ping).
4. Closing in each pinger is wrong: the first close ends the caller's range early and the other pingers panic sending on, or closing, a closed channel.
