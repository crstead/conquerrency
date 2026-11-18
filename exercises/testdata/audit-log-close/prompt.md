## What it should do
`Log` writes audit entries in a background goroutine, so that `Add` returns **without waiting for a write** while there is room in the queue.

`Close` returns **only once every added entry has been written**, so the caller can read whatever `write` wrote to straight away, without any locking.

## What goes wrong
`Close` can return while entries are still waiting or being written.

## Your task
Fix `Log` so that `Close` keeps its promise, and `Add` still doesn't wait for slow writes while fewer than `capacity` entries are queued.
