## What it should do
A `Counter` counts page views for a web server.

- Every request handler runs in its own goroutine and calls `Inc` once per view, so many `Inc` calls run at the same time.
- A dashboard calls `Value` from another goroutine while views are still coming in.
- **No view is ever lost:** once all the `Inc` calls have returned, `Value` returns exactly how many there were.
- `Value` never goes backwards between one call and the next.
- A zero `Counter` (declared with `var c Counter`) is ready to use and starts at 0.

## What goes wrong
The example test fails under the race detector.

## Your task
Fix `Counter` so it does everything its comments promise.
