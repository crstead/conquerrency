The timeline, with posting at 100ms per transaction:

- 0ms: transactions 1–4 fill a journal. `flush` numbers it journal 1 and starts `go b.post(1, ...)`, which takes 400ms.
- 100ms: transaction 5 starts a new journal. 150ms: the feed closes, so `flush` starts `go b.post(2, ...)` for the tail, which takes 100ms. `importFeed` returns.
- At that moment neither post has finished, so it prints `import returned with 0 of 5 transactions in the books`.
- 250ms: journal 2 reaches the books first. They expect journal 1, so it's rejected.
- 400ms: journal 1 arrives and is posted.

```
import returned with 0 of 5 transactions in the books
journal 2 rejected: expected journal 1
journal 1 posted: 4 transactions
books: 4 of 5 transactions
```

Numbering the journals in order isn't the same as delivering them in order. Each `go b.post` is a goroutine of its own, and nothing orders one goroutine after another, so the journals arrive in whatever order the posts finish. Here the smaller, later journal finishes first. Transaction 5 never reaches the books: its journal was rejected, and nothing posts it again.

It's worse at shutdown. `importFeed` returns as soon as it has *started* the last post, not when the posts are done. A service that exits once the import returns, as a job or a deploy would, kills both posts: none of the five transactions reach the books, though `importFeed` has returned as if the import were complete. The tail is the batch most at risk, since its post is always the one that's just begun.

Flushing a batch is only finished when the batch is written. A batcher that hands its flushes off to other goroutines has to keep both things a synchronous flush gives for free: order (one journal after another) and completion (returning only once everything is written). One poster goroutine, fed by a buffered channel of journals, keeps the feed moving while posts run, posts them one at a time in order, and lets `importFeed` wait for it at the end:

```go
journals := make(chan []Txn, 16)
posted := make(chan struct{})
go func() {
	defer close(posted)
	seq := 0
	for j := range journals {
		seq++
		b.post(seq, j)
	}
}()
flush := func() {
	t.Stop()
	journals <- journal
	journal = nil
}
...
case txn, ok := <-feed:
	if !ok {
		if len(journal) > 0 {
			flush()
		}
		close(journals)
		<-posted
		return
	}
```

(The `nil` after each send matters too: the poster now owns the slice it was sent.) Journal 2 now waits behind journal 1: journal 1 is posted at 400ms and journal 2 at 500ms, and `importFeed` returns then. It prints `import returned with 5 of 5 transactions in the books`, `journal 1 posted: 4 transactions`, `journal 2 posted: 1 transactions` and `books: 5 of 5 transactions`.

## Answer
It prints `import returned with 0 of 5 transactions in the books`, `journal 2 rejected: expected journal 1`, `journal 1 posted: 4 transactions` and `books: 4 of 5 transactions`.

- Each journal is posted in its own goroutine, and nothing orders them: journal 2 (1 transaction, 100ms, started at 150ms) finishes at 250ms, before journal 1 (400ms from 0), so the books reject it.
- `importFeed` returns when it has started the last post, not when the posts have finished, so nothing is in the books yet.
- Transaction 5 is lost (its journal was rejected). If the service exited when `importFeed` returned, both posts would be killed and nothing would reach the books.
- Fix: one poster goroutine reading journals from a buffered channel, posting them one at a time in order; `importFeed` closes the channel at the end and waits for the poster to finish. It then prints `5 of 5` when it returns, journals 1 and 2 posted in order, and `books: 5 of 5 transactions`.

## Rubric
1. It prints that the import returned with 0 of 5 in the books, then journal 2 rejected, journal 1 posted, and 4 of 5 transactions in the books.
2. Each journal is posted in its own goroutine, so they reach the books in the order the posts finish, not the order they were numbered: the small tail journal overtakes journal 1 and is rejected, losing transaction 5.
3. `importFeed` returns after starting the posts, not after they've finished, so the import looks complete with nothing written, and a shutdown then loses every journal still in flight.
4. Fix: hand journals to one poster goroutine through a channel (in order, one at a time), and have `importFeed` close it and wait for the poster before returning; then all 5 transactions are posted in order.
