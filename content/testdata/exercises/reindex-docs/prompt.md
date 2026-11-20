A search service rebuilds its index from the document store every night. `Reindex` pages through the store's document IDs in one goroutine and indexes them in a few worker goroutines, all in one `errgroup`.

## Your task
There is a bug in `Reindex`. Fix it so it meets the requirements below, keeping the lister and the workers.

## Requirements
- Every document is indexed exactly once, with at most `workers` being indexed at a time, and `workers` busy while documents are waiting. `workers` is at least 1.
- **If listing a page or indexing a document fails, the rebuild is aborted at once** and `Reindex` returns that first error, wrapped as it is now.
- If the caller's `ctx` is done first, the rebuild is aborted at once and `Reindex` returns an error wrapping `ctx.Err()`.
- When `Reindex` returns, nothing it started is still running, however it ended.
- The store can hold millions of documents.
