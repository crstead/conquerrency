The pool itself is fine: a feeder that closes `jobs`, a fixed number of workers, and `results` closed after `wg.Wait`. The problem is what goes through it. A worker sends just the checksum, and the loop appends checksums in the order they arrive, which is the order they **finish**. When files take the same time that often looks like input order; as soon as a big file is early in the list, its checksum arrives late and everything after it shifts.

Nothing that reaches the collecting loop says which file a checksum belongs to, so the fix is to carry the position through the pool. The simplest way is to hand out indexes and let each worker write the result straight into its slot:

```go
sums := make([]string, len(files))
...
for i := range jobs {
	sums[i] = sum(files[i])
}
...
wg.Wait()
return sums
```

This is race-free even though several goroutines write the same slice: each index is handed out once, so no two goroutines touch the same element, and `wg.Wait` returning happens after every worker's writes, so the read in `return` sees them all. The `results` channel and its closer aren't needed any more. (Sending `{i, sum}` pairs on `results` and storing `sums[r.i] = r.sum` in the collecting loop works just as well.)

Tempting fixes that fail:

- Sorting the checksums. The output is now the same on every run, but in the order of the checksums' text, which has nothing to do with the order of the files.
- One goroutine per file writing its slot. The order is right, but `workers` is ignored and every file is hashed at once.
- Computing the checksums in a plain loop. Right order, never over the limit, but one at a time.

## Rubric
1. Workers send only the checksum, and the loop appends them in the order they finish, so a slow early file shifts every later checksum: nothing tells the loop which file a checksum is for.
2. Carry the index through the pool: hand out indexes (or send `{index, checksum}` results) and place each checksum at `sums[i]` in a slice of `len(files)`.
3. Writing distinct elements of a preallocated slice from different workers is race-free, and `wg.Wait` makes every write visible before `Checksums` returns; the pool still bounds the work to `workers` at once.
