A completed send tells you something different depending on the channel. A send into a buffer means there was room; the writer may not have looked at the entry yet. A send on an unbuffered channel means the writer has received it; it may not have written it yet.

`Close` in the starter only closes the channel. Entries can still be in the buffer, or in the middle of `write`, when it returns. The caller then reads what `write` is still appending to: a data race, and some entries missing.

Making `entries` unbuffered is the tempting fix, but it fails twice. `Add` now waits for the writer to finish its previous write before it can hand over the next entry, so the queue is gone. And the last `Add` completes as soon as the writer receives that entry, so `Close` still returns while it's being written.

Waiting until `len(l.entries)` is 0 has the same flaw: an empty buffer means the writer has received everything, not written everything. Sleeping in `Close` just guesses how long the writes take, and a slow disk or a busy machine breaks the guess.

What `Close` needs is a signal that only the writer can give, and only after its last write. In the solution, the writer goroutine sends on a `done` channel once its `range` loop ends, and `Close` closes `entries` and then receives from `done`.

That receive also orders the memory: everything `write` did happens before `Close` returns, so the caller can read it without locking.

The buffer on `entries` stays, because it is what lets `Add` return without waiting. The buffering was never the bug; relying on the channel to say when the work was done was.

## Rubric
1. A completed buffered send only means there was room, so `Close` (which only closes the channel) returns while entries are still queued or being written; the caller's read then races with the writer and misses entries.
2. An unbuffered send, or an empty buffer, only means the writer has received the entry, not written it, so neither makes `Close` wait for the last write; unbuffered also makes `Add` wait for every write.
3. `Close` must wait for a signal from the writer goroutine sent after its last write (for example a `done` channel it sends on or closes when its `range` loop ends), which also makes the writes visible to the caller.
