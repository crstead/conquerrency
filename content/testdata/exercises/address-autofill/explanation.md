postfinder answers first, at 15ms, and `autofill` returns its address with `took`. Returning cancels the context, so addressly and geopost, still waiting for their answers, give up at once. Each of their goroutines then writes how long its lookup took into `took[i]`, about 15ms, and sends its `context canceled` answer into the buffer.

Meanwhile `run` has the same slice, and reads all three entries to record them. Nothing orders a loser's `took[i] = ...` before or after `run`'s read of `took[i]`: they're a write and a read of the same memory from two goroutines, without synchronisation. That's a data race, and the race detector reports it on every run. Without `-race`, what the dashboard gets for each loser depends on which goes first: `0s` if `run` reads before the goroutine has written, `15ms` if after, and it changes from run to run. (In principle a data race allows worse than either; in practice you see both.) Neither is a real latency: a loser was cut off when postfinder won, so its 15ms says when it was cancelled, not how fast it is.

postfinder's entry is always right, `15ms`. Its goroutine writes `took[i]` before it sends its answer on `answers`, and the send happens before `autofill`'s receive of it, so the write happens before anything `autofill` and `run` do afterwards. The same would hold for a provider whose error had been received. It's exactly the entries of the goroutines whose answers nobody received that are unordered: a race's winner is synchronised with the caller, and its losers aren't.

That's the general trap: after a first-response race returns, the losers are still running, so the caller mustn't share memory with them. Returning a slice they write to does exactly that.

To fix it, don't share: let each provider's goroutine report its own latency, e.g. call `record(p.name, time.Since(start))` from the goroutine (with `record` safe for concurrent use, as a metrics client is), marking cancelled lookups as such, rather than returning `took`. Or send the latency with each answer and have a goroutine that receives all `len(providers)` answers report them after `autofill` has returned. Either way the customer gets the address at 15ms, and the dashboard gets every provider's figure. Waiting for every goroutine before reading `took` (a `WaitGroup`) also removes the race, but then every checkout waits for all three providers.

## Answer
The dashboard always gets `postfinder: 15ms`; addressly and geopost show `0s` or about `15ms`, changing from run to run, and never their real latency. It's a data race.

- postfinder wins at 15ms; `autofill` returns `took` and cancels the others, which then give up and write `took[i]` while `run` reads `took`. No synchronisation orders those writes and reads, so it's a data race (the race detector reports it every time), and what's read depends on which goes first.
- The winner's entry is safe: its write comes before its send on `answers`, which happens before `autofill` receives it, so it happens before `run`'s read. The losers' answers are never received, so nothing orders their writes.
- Even without the race, the losers' figures are the time until they were cancelled, not their latency.
- Fix: don't share memory with the losers. Each goroutine reports its own latency (a concurrency-safe `record` called from the goroutine, or the latency sent with the answer to a goroutine that reports them all); waiting for all of them before reading would make the customer wait for the slowest.

## Rubric
1. postfinder's latency is always 15ms; addressly's and geopost's come out as `0s` or ~15ms, varying between runs, and are never their real latency, since they're cancelled when postfinder wins.
2. It's a data race: the losing goroutines write `took[i]` after `autofill` has returned and cancelled them, while `run` reads `took`, with nothing ordering the two.
3. The winner's entry is safe because its write comes before its send on `answers`, which happens before the receive in `autofill`; the losers' sends are never received.
4. Fix: don't share state with the losers after returning: each goroutine reports its own latency to a concurrency-safe recorder (or sends it to a collecting goroutine), rather than waiting for all of them.
