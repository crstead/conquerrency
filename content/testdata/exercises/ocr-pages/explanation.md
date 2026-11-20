The starter gets the order right with slots, `texts[i]`, and bounds the work with a semaphore. But it learns that a page is done only through `wg.Wait`, which answers one question: is *every* page done? So the sending can't start until the slowest page has been read, and the viewer stays blank until then.

Streaming in order needs to know, for each page separately, when it's done. Give every page its own signal: the reader writes `texts[i]` and then closes `ready[i]`. A sender goroutine goes through the pages in order, waits on `<-ready[i]` and sends `texts[i]`. The close happens before the receive it unblocks, so the sender is guaranteed to see the text, and waiting in page order means each text goes out exactly when its page and all the earlier ones are done.

The readers still have to be started while the sender is waiting, so starting them, with the semaphore, moves into a goroutine of its own. A reader releases its slot as soon as its page is read, not when the text is sent, so a slow page 1 doesn't stop the other workers from carrying on with pages 2, 3 and 4; when page 1 is done, its text and every finished text after it go out at once.

A buffered channel of one per page, which the reader sends its text on, does the same job as a slot plus a ready channel. A reorder buffer also works: the readers send `{index, text}` on one channel, and the sender keeps early arrivals in a map until the next index it needs turns up.

Tempting fixes that fail:

- Sending each text as soon as its page is read. That streams, but in the order pages finish, not page order.
- A fixed pool sending each text on its page's own **unbuffered** channel. The order is right, but a worker that finishes page 3 is stuck in that send until the sender gets to page 3, so it can't start another page: fewer than `workers` pages are being read, and the document takes longer.
- A buffered channel per page, but with every page started at once. In order and streaming, but `workers` no longer limits anything.

## Rubric
1. `wg.Wait` only says that every page is done, so the starter can't send any text until the slowest page has been read.
2. Each page needs its own completion signal (a `ready[i]` channel closed after writing `texts[i]`, a buffered channel of one per page, or `{index, text}` results with a reorder buffer), and a sender that waits on them in page order and sends each text as soon as it and the earlier ones are ready.
3. The readers must keep running while the sender waits: start them from their own goroutine and release a worker's slot when its page is read, not when its text is sent; an unbuffered per-page channel holds a finished worker until its turn and cuts the parallelism.
