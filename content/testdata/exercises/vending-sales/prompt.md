A vending machine company collects every sale its machines make. On each machine, a `Recorder` buffers the sales and uploads them to head office in batches. The machine's shutdown routine closes it, and so does a watchdog that restarts the machine when it misbehaves.

## Your task
There is a bug in `Recorder`. Fix it so it meets the requirements below.

## Requirements
- `Add` and `Close` are called from many goroutines at once, and `Close` may be called any number of times.
- When `size` sales are buffered, `Add` uploads them as one batch and returns the upload's error.
- **If an upload fails, head office has stopped accepting this machine's sales, so the recorder closes itself.** By the time the call that made the failed upload returns, the recorder is closed.
- Closing uploads the sales still buffered, if there are any. Once the recorder is closed, `Add` returns `ErrClosed`.
- Every `Close` returns the same result: the error of the upload made when it closed, or nil. A `Close` that arrives while another is still running waits for it to finish.
- Every sale `Add` accepts is uploaded exactly once, unless its upload fails.
