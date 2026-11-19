A `Counter` counts page views for a web server.

## Your task
The example test fails under the race detector. Fix `Counter` so it meets the requirements below.

## Requirements
- Every request handler runs in its own goroutine and calls `Inc` once per view, so many `Inc` calls run at the same time.
- A dashboard calls `Value` from another goroutine while views are still coming in.
- **No view is ever lost:** once all the `Inc` calls have returned, `Value` returns exactly how many there were.
- `Value` never goes backwards between one call and the next.
- A zero `Counter` (declared with `var c Counter`) is ready to use and starts at 0.
