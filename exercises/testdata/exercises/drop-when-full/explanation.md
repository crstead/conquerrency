A `select` with a `default` case never blocks. If one of the other cases can proceed right now, it runs that case; otherwise it runs `default` at once. So `Log` is a send that happens only if there is room, and `Flush` receives only while there is something to receive.

`run` logs five lines into a buffer of 3. "start", "load" and "parse" fill the buffer; for "save" and "stop" the send can't proceed, so `default` runs and those lines are silently thrown away.

`Flush` receives the three buffered lines, finds the channel empty and returns. Then "exit" fits into the now-empty buffer, and the second `Flush` returns it. The program prints `[start load parse] [exit]`.

That is the price of a non-blocking send: when the receiver falls behind, values are dropped without any error. For a logger that can be an acceptable trade, but it has to be a deliberate one (and the drops are worth counting).

With an unbuffered channel, a send can proceed only when another goroutine is blocked receiving on that channel at the same moment. Nothing ever is: the only receives are `Flush`'s, which run in the same goroutine, after the sends.

So every `Log` takes the `default` case, every line is lost, and it prints `[] []`.

Combining `default` with an unbuffered channel is almost always a mistake unless a receiver is known to be waiting.

`Next` is a busy-wait. When the channel is empty, the `select` takes `default` immediately and the loop goes straight round again, so while it waits the goroutine keeps one CPU core fully busy (about 200ms of CPU for every 200ms of waiting) instead of sleeping.

A plain receive does the waiting properly: `func (l *Logger) Next() string { return <-l.lines }` blocks, using no CPU, until a line arrives.

`default` belongs in code that has something else useful to do when nothing is ready, not in a loop that just tries again.

## Answer
It prints `[start load parse] [exit]`.

- `Log` uses `select` with `default`, so it sends only if the buffer of 3 has room: "start", "load" and "parse" fill it, and "save" and "stop" hit `default` and are dropped silently.
- `Flush` receives until the channel is empty (then `default` returns), giving the three lines; "exit" then fits in the emptied buffer and the second `Flush` returns it.
- With an unbuffered channel a send proceeds only if a receiver is already blocked waiting, and none ever is (`Flush` runs later in the same goroutine), so every line is dropped and it prints `[] []`.
- `Next` busy-waits: with the channel empty, `default` runs at once and the loop spins, keeping a CPU core busy for as long as it waits; it should be a plain blocking receive, `return <-l.lines`.

## Rubric
1. It prints `[start load parse] [exit]`: a send in a `select` with `default` happens only if it can proceed at once, so once the buffer of 3 is full, "save" and "stop" are silently dropped; "exit" fits after the first `Flush` has emptied the buffer.
2. With an unbuffered channel a send can proceed only when a receiver is already waiting; none ever is, so every line is dropped and it prints `[] []`.
3. `Next` is a busy loop: with nothing to receive, `default` runs immediately and the loop goes round again, burning CPU while it waits; a plain `<-l.lines` blocks without using CPU.
