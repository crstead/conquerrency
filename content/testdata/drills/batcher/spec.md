Write `Batch(in, size, maxWait, flush)`: it receives items from `in` and passes them to `flush` in batches, in the order they arrived. It returns once `in` is closed.

- A batch is flushed as soon as it has `size` items (`size` is at least 1).
- A batch that isn't full is flushed `maxWait` after its first item arrived: with `size` = 10, `maxWait` = 1s and items at 0s, 0.5s and 2s, `flush` gets the first two at 1s and the third at 3s.
- When `in` is closed, flush what's left straight away, then return.
- Never flush an empty batch. Each slice passed to `flush` is the callee's to keep: don't reuse it for the next batch.
- Call `flush` from `Batch`'s own goroutine, never concurrently with itself.
- Use one `time.Timer`, made once, started when a batch gets its first item, and stopped when the batch is flushed early and when you return. No `time.After`, `time.AfterFunc`, `time.Sleep` or tickers.
