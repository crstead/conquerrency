"The sender closes" is the right rule when there is one sender. `scanShard` follows it, and with one shard `Scan` works.

With several shards there are several senders on the same channel, and each of them closes it when it's done.

The first scanner to finish closes `out`, which ends the caller's range early; every other scanner then panics, with "send on closed channel" if it still has a row to send, or "close of closed channel" when it reaches its own `close`.

With several senders, none of them knows it's the last, so none of them may close.

Take the close out of `scanShard` and give it to the one place that can know when every scanner is done: a `sync.WaitGroup`. Start each scanner with `wg.Go` (Go 1.25+; it adds 1 to the counter before starting the goroutine and calls `Done` when it returns), then close once after `wg.Wait`:

```go
go func() {
	wg.Wait()
	close(out)
}()
return out
```

The wait and the close need their own goroutine. `out` is unbuffered, so a scanner's send completes only when the caller receives, and the caller can't receive until `Scan` returns. With no shards the counter is already 0, so the channel is closed straight away.

Tempting fixes that fail:

- Guarding the close with `sync.Once`, so only the first scanner to finish closes. There's no double close any more, but that first close still ends the caller's range early, and slower scanners still panic sending on the closed channel.
- `defer close(out)` in `Scan`. It closes once, but as soon as the scanners have been started rather than when they've finished, so their sends panic.
- `wg.Wait(); close(out)` in `Scan` before `return`. Every scanner blocks on its send because nobody can receive yet, so `wg.Wait` never returns: a deadlock.

## Rubric
1. With several senders on one channel, a sender closing when it's done is wrong: the first close ends the caller's range early, and the other senders panic sending on, or closing, the closed channel.
2. The close belongs to whoever knows that every sender is done: track the scanners with a `sync.WaitGroup` (`wg.Go`, or `wg.Add(1)` before each `go`) and close `out` once, after `wg.Wait` returns.
3. The `wg.Wait(); close(out)` must run in its own goroutine so `Scan` returns at once and the caller can receive; waiting before returning deadlocks on the unbuffered sends.
4. Closing exactly once isn't enough: guarding a scanner's close with `sync.Once`, or closing as soon as the scanners are started, still closes while other scanners have rows to send.
