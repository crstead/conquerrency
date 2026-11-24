A payments company receives card settlement files from the bank all day. Each file's entries are added to a `Writer`, which writes them to the accounting database in batches. Once a file's entries are added, the importer calls `Flush` and then acknowledges the file to the bank, which deletes it: an entry that isn't in the database by then is gone.

## Your task
There is a bug in `Writer`. Fix it so it meets the requirements below.

## Requirements
- Entries are written in the order they were added, in batches of at most `size`: as soon as a batch is full, or `maxWait` after its first entry if it isn't full by then. `write` is never called with an empty batch, nor by two goroutines at once.
- `Add` doesn't wait for a write in progress (up to 64 entries may be queued).
- **`Flush` returns once every entry added before it was called has been written.** With nothing waiting, it returns at once.
- `Close` writes the entries still waiting and returns once they're written. `Add` and `Flush` aren't called after `Close`, and are called from one goroutine (the importer).
