## What it should do
A `Signal` tells a background worker that it has work to do again, for example rebuilding a search index after files change. A file watcher calls `Request` whenever something changes; the worker loops, calling `Wait` and then rebuilding.

Requests that pile up while the worker is busy collapse into a single rebuild, and `Request` never holds up the file watcher.

## What goes wrong
A second `Request` before the worker waits never returns.

## Your task
Fix `Signal` so it does everything its comments promise.
