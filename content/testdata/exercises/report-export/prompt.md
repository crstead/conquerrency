A retail chain's managers download monthly sales reports as PDFs. Rendering one takes seconds, and at the start of each month dozens of managers ask for the same report at once, so `Exporter` makes concurrent exports of one month share a single render. The charting library it uses panics on some malformed sales data, which must not take the service down.

## Your task
There is a bug in `Exporter`. Fix it so it meets the requirements below.

## Requirements
- Concurrent `Export` calls for the same month share one render: they all get its PDF, or all get its error.
- A render that panics is an error, not a crash: **every caller sharing it gets an error wrapping `ErrRenderFailed`**. An error that `render` returns is passed on as it is.
- Once a render has finished, the next `Export` for that month renders again (the sales data may have been corrected).
- Exports of different months don't wait for each other. `Export` is called from many goroutines at once.
