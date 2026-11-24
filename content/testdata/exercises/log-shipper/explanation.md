`out <- batch` doesn't send the lines; it sends a slice header, a pointer to `batch`'s backing array with a length. `batch = batch[:0]` then makes a new header for the same array with length 0. So the next `append` writes into the very array the uploader has just been handed. Every batch `collect` sends is a view of one three-element array.

Step by step:

- `collect` fills the array with lines 1–3 and sends it. `upload` receives the header and spends 10ms sending it.
- Meanwhile `collect` appends lines 4–6 into the same array, overwriting lines 1–3, and blocks sending the second batch.
- `upload` now reads its first batch, and finds lines 4–6 there. It takes the second batch (the same array again).
- `collect` appends line 7 into element 0, `lines` is closed, and it sends the tail, `[line 7]`, and waits.
- `upload` reads the second batch: line 7, then lines 5 and 6 from before. Then the tail: line 7.

So it prints:

```
order 1001 shipped | order 1002 paid | order 1003 placed
order 1002 refunded | order 1002 paid | order 1003 placed
order 1002 refunded
```

Lines 1–3 (`order 1001 placed`, `order 1001 paid`, `order 1002 placed`) never reach the aggregator; `order 1002 paid` and `order 1003 placed` arrive twice and `order 1002 refunded` twice. Seven lines went in and seven came out, so a count wouldn't even notice.

It is a data race: `collect`'s appends write array elements that `upload` reads, with nothing ordering them. The channel send orders what came *before* it (lines 1–3) before the receive, but not the writes that come after it. The race detector reports it on every run. The output above is what happens with these timings, but under the memory model a racing read can see anything, even a half-written string.

Neither suggestion helps. A buffered `out` makes it worse: `collect` no longer waits for the uploader at all, so it overwrites batches before they're even received, and more of them are lost. A faster aggregator only narrows the window: the uploader might finish reading before the next append, or might not, and the race is there either way. The problem isn't timing, it's that both goroutines use one array.

A batch handed off to another goroutine belongs to that goroutine. The collector has to start each new batch in memory of its own:

```go
if len(batch) == batchSize {
	out <- batch
	batch = make([]string, 0, batchSize) // or batch = nil
}
```

Then it prints the seven lines in order, in batches of 3, 3 and 1. The allocation the comment wanted to avoid is one small slice per batch, a trivial cost next to an upload. If allocation really mattered, the uploader would have to hand each buffer back when it's done with it (a channel of free buffers, or a `sync.Pool` with the uploader calling `Put`), so that ownership passes explicitly both ways.

## Answer
It prints `order 1001 shipped | order 1002 paid | order 1003 placed`, then `order 1002 refunded | order 1002 paid | order 1003 placed`, then `order 1002 refunded`. The first three lines are lost, and lines 5–7 arrive twice.

- `out <- batch` hands over a slice header pointing at `batch`'s backing array; `batch[:0]` keeps the same array, so the next batch's appends overwrite the batch the uploader holds before it has read it (it reads after its 10ms).
- It is a data race: the appends and the uploader's reads aren't ordered (the send orders only what came before it). A buffered `out` makes it worse (`collect` doesn't wait at all), and a faster aggregator only narrows the window.
- Fix: start each batch with a new slice after sending (`batch = make([]string, 0, batchSize)` or `nil`), so a sent batch belongs to the uploader; or have the uploader return buffers explicitly.

## Rubric
1. The aggregator gets lines 4–6, then line 7 with lines 5–6 again, then line 7: lines 1–3 are lost and others duplicated.
2. Sending a slice hands over a header pointing at the same backing array, and `batch[:0]` reuses that array, so the next batch's appends overwrite the batch the uploader still holds.
3. It's a data race (the appends aren't ordered with the uploader's reads); a buffered channel makes it worse and a faster uploader only narrows the window.
4. Fix: each new batch gets its own slice after the send (`make` or `nil`), so the sent batch belongs to the uploader.
