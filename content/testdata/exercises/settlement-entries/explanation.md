`Add` puts an entry in a buffered channel and returns; the loop takes it from there later. So when `Flush` is called, some of the entries added before it may still be sitting in the buffer, not yet in `batch`. The flush request arrives on a different channel, and when the loop's `select` finds both the buffer and the request ready, it picks one at random. If it picks the request, it writes the batch it has, closes `written`, and `Flush` returns while the rest of the file's entries are still queued. The importer acknowledges the file, the bank deletes it, and if the service stops before those entries are written, they're lost. Even if they're written a moment later, `Flush`'s promise was broken.

The cause is that there are two channels, and nothing orders one against the other. A flush is a barrier: it must come after everything added before it. The simple way to get that is to send it down the same channel as the entries, behind them:

```go
type op struct {
	entry   Entry
	written chan struct{} // set for a flush request
}

func (w *Writer) Flush() {
	written := make(chan struct{})
	w.in <- op{written: written}
	<-written
}
```

A channel delivers in order, so by the time the loop receives the request, it has received every entry added before it, and they're in `batch` (or already written for being full). It writes the batch, if there's anything in it, and closes `written`. Close works as before: closing `in` also comes after every entry sent.

Another correct fix keeps the two channels and has the loop drain the buffer before it answers a flush: a loop of non-blocking receives from `in` until it's empty, writing full batches as it goes. Since the importer's `Add`s finished before it called `Flush`, they're all in the buffer by then. A `select` that only prefers `in` (try `in` with a `default` first, then the full `select`) is not enough: entries can arrive between the two, and then both cases are ready again.

Tempting fixes that fail:

- An unbuffered `in`. Each `Add` then returns only once the loop has the entry, so a later `Flush` does find it in the batch. But `Add` now waits for every write in progress, and the importer stalls behind the slow database.

## Rubric
1. Entries added before `Flush` may still be in `in`'s buffer, and the flush request comes on another channel: the `select` picks between them at random, so `Flush` can return before those entries are written.
2. Nothing orders the two channels against each other; a flush has to be a barrier behind every entry added before it.
3. Fix: send flush requests down the same channel as the entries (so they arrive in order), or drain `in` before answering a flush; making `in` unbuffered would make `Add` wait for writes.
