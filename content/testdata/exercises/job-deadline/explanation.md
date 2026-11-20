The backup takes 100ms against a deadline of 300ms. `t.Stop()` stops the timer before it fires and returns true, the callback never runs, and `runJob` returns `done`.

The reindex takes 400ms. At 300ms the timer fires, and `time.AfterFunc` runs the callback in a goroutine of its own. The callback calls `page`, which takes 200ms, and only then sets `status`.

At 400ms the job returns. `t.Stop()` returns false, because the timer has already fired, so `runJob` leaves `status` alone and returns it. The callback is still in `page`, so `status` is still `running`. It prints `backup: done` and `reindex: running`: a job that overran by 100ms is reported as still running, which is neither what happened nor what the author meant. The callback sets `timed out` at 500ms, but nobody reads it again.

`Stop` returning false means only that the timer has fired (or was already stopped), so the callback has been started in its own goroutine. It doesn't mean the callback has finished, or even begun running, and `Stop` doesn't wait for it. Nothing orders the callback's write to `status` with `runJob`'s read, so this is a data race whatever the timing: the race detector reports it, here the write at 500ms against the read at 400ms. With a shorter `page` the read could see either value, and since a string is two words (pointer and length), a racy read can even see half of each.

The return value of `Stop` is itself the answer to "did the job make its deadline?". It is decided once, inside the timer, so `runJob` and the callback can never both think they won. Use it directly, and keep the callback away from `status`:

```go
t := time.AfterFunc(deadline, func() { page(name) })
work()
if t.Stop() {
	return "done"
}
return "timed out"
```

Now nothing is shared and there is no race. It prints `backup: done` and `reindex: timed out`, every time. If the caller also needs the page to have gone out before `runJob` returns, the callback can close a channel when `page` returns, and `runJob` waits on it when `Stop` returned false. If the callback must record something itself, it has to synchronise with the reader: a mutex, or an atomic `CompareAndSwap` on a state that both sides use to claim the outcome.

## Answer
It prints `backup: done` and `reindex: running`, which is not what was meant: the reindex overran and should be reported as timed out.

- The backup finishes before its deadline, so `Stop` returns true and it is `done`.
- The reindex's timer fires at 300ms and the callback starts in its own goroutine, but it is still in `page` (until 500ms) when the job ends at 400ms. `Stop` returns false and `runJob` returns `status`, which is still `running`.
- `Stop` returning false only means the callback has been started; it doesn't wait for it to finish, and nothing synchronises the callback's write to `status` with `runJob`'s read, so it's a data race (the race detector reports it).
- Fix: decide from `Stop`'s result alone (`if t.Stop() { return "done" }; return "timed out"`) and have the callback only page, so nothing is shared; to wait for the page as well, have the callback close a channel and wait on it when `Stop` returned false.

## Rubric
1. It prints `backup: done` and `reindex: running`: the reindex's callback is still paging when the job ends, so `status` hasn't been set yet, and the overrun isn't reported as one.
2. `Stop` returning false means only that the timer fired and the callback was started in its own goroutine; it says nothing about whether the callback has finished, and doesn't wait for it.
3. The callback's write to `status` and `runJob`'s read aren't synchronised, so it is a data race whatever the timing (the race detector reports it), not just a wrong value.
4. Fix: let `Stop`'s result decide the status (`done` if it returns true, `timed out` otherwise) and keep the callback from writing shared state (or synchronise it, e.g. a channel the callback closes when done).
