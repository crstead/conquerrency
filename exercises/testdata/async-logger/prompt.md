## What it should do
A `Logger` writes log lines from one background goroutine, so the request handlers that call `Log` don't wait for slow disk writes.

At shutdown the server calls `Close`, which writes out every line already accepted, while handlers that haven't finished yet may still be calling `Log`.

## What goes wrong
A `Log` after `Close` crashes the program.

## Your task
Fix `Logger` so it does everything its comments promise, however `Log` and `Close` overlap.
