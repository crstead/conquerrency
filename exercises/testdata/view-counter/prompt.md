## What it should do
`Counter` counts page views for a web server. Every request handler runs in its own goroutine and calls `Inc`, and a dashboard calls `Value` while requests are still coming in. No view may ever be lost.

A zero `Counter` is ready to use.

## What goes wrong
The example test fails under the race detector.

## Your task
Fix `Counter` so it does everything its comments promise.
