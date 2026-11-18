The writer goroutine is already right. `for line := range l.lines` keeps receiving after the close until the buffer is empty, so closing `lines` and waiting on `done` writes out every queued line. The close is the right signal; the trouble is when it happens.

A send on a closed channel panics. So a channel may only be closed once no send on it can still happen. With one sender, that sender knows. Here every handler that calls `Log` is a sender, and none of them knows when the others are done.

So `Log` has to return `ErrClosed` after `Close`, and checking a flag first is the obvious start. But a check followed by a send is two steps. If `Close` can run between them, the check says "open" and the send then hits the closed channel. Locking the flag alone doesn't help: what must not be split is the check together with the send.

Hold a lock across both. `Log` takes `mu.RLock`, returns `ErrClosed` if `closed` is set, otherwise sends, then unlocks. `Close` takes `mu.Lock`, which waits for every `Log` in the middle of a send, sets `closed`, closes `lines` and unlocks. Then it waits on `done` outside the lock. A read lock lets many handlers log at once; a plain `sync.Mutex` is correct too.

A `Log` holding the lock may wait for room in a full buffer. That can't deadlock: the writer goroutine doesn't need the lock, so it keeps draining.

Tempting fixes that fail:

- Locking only the flag check (or using an atomic flag), then sending after the unlock. `Close` can still close between the check and the send, so the send panics; the race detector reports the send and the close as a data race even on runs where the timing happens to work.
- A `quit` channel that `Close` closes first, with `Log` selecting between `<-quit` and the send, while `Close` still closes `lines`. When both cases are ready `select` picks either one, and a `Log` that is already sending isn't stopped, so sends still race with the close.
- Never closing `lines`: the writer selects on `quit` and returns when it fires. Nothing panics, but the lines still in the buffer are dropped, although `Log` accepted them.
- Dropping the channel and writing under a mutex inside `Log`. It is safe, but every caller now waits for the slow write, which is what the Logger exists to avoid.

## Rubric
1. Sending on a closed channel panics, so `lines` may only be closed once no `Log` can still send on it; with many callers of `Log`, no sender can know that, so `Close` must make sure of it.
2. The "is it closed?" check and the send must happen under one lock (e.g. `RLock` in `Log`, `Lock` in `Close` around setting the flag and the close); checking a locked or atomic flag and then sending after it is a race that still panics.
3. Keep closing `lines` and let the writer's `range` drain the buffered lines, then have `Close` wait for the writer to finish; stopping the writer with a separate quit signal drops lines that were already accepted.
4. Waiting for the lock in `Log` while the buffer is full doesn't deadlock, because the writer goroutine doesn't need the lock.
