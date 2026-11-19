`for w := range ch` keeps receiving until the channel is **closed** and drained. Running out of values isn't enough: once the goroutine in `Words` has sent the last word and returned, `Longest` is still waiting for a next value that can never come, and the program deadlocks.

The fix is to close the channel in the goroutine that sends, after its last send (`defer close(ch)` at the top of that goroutine). Only the sender knows when there is nothing more to send, and closing is how it tells receivers.

Two tempting fixes don't work:

- Closing in `Words` itself, outside the goroutine (`defer close(ch)` in `Words`, or `close(ch)` before `return`). That close isn't ordered after the sends, so the goroutine sends on a closed channel and panics.
- Making `Longest` count the words and receive exactly that many. `Longest` then returns, but the channel is still never closed, so any caller that ranges over `Words` still blocks forever.

## Rubric
1. A `range` over a channel only ends when the channel is closed (and drained); the goroutine in `Words` never closes it, so `Longest` blocks forever after the last word.
2. The fix is to close the channel inside the sending goroutine after its last send (e.g. `defer close(ch)` in the goroutine), because only the sender knows when it has finished.
3. Closing in `Words` outside the goroutine isn't ordered after the sends, so the goroutine panics with "send on closed channel"; counting receives in `Longest` instead leaves `Words` unusable with `range`.
