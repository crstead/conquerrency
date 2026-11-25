`Next` uses strict priority: a non-blocking look at `stat` first, and only if nothing is there, a blocking `select` on both channels. Each call on its own is right. The trouble is what happens over many calls: as long as a stat sample is waiting at the moment of each call, the first `select` takes it, and the routine channel isn't looked at. On a busy evening the emergency department sends stat samples faster than the analyser runs them, so the stat queue is never empty and the routine samples wait until it is, which can be hours. Nothing is blocked and nothing is wrong with any single decision; one kind of work is simply never chosen. That is starvation.

Strict priority is only safe when the high-priority work can't keep the queue full. When it can, the priority has to be bounded. Here the rule is that a routine sample gets the next turn once 3 stat samples have run in a row:

```go
if r.statRun >= maxStatRun {
	select {
	case s := <-r.routine:
		return r.took(s, false)
	default:
	}
}
// then the priority select as before, counting stat samples in statRun
// and setting it back to 0 for a routine one
```

The counter needs no lock because only the analyser's goroutine calls `Next`. Every stat sample counts, including one taken by the blocking `select` when nothing else was waiting, and every routine sample resets it, however it was chosen. Stat samples still get at least three quarters of the analyser when both kinds are waiting, and all of it when no routine sample is.

Tempting fixes that fail:

- A single `select` over both channels. Go picks at random among ready cases, so neither kind starves, but stat samples no longer go first: with both waiting, it's a coin toss.
- Taking a routine sample after every stat one. Nothing starves, but routine samples now get half the analyser on a busy evening, not a quarter.
- Counting calls rather than stat samples in a row (every fourth call prefers routine). Right after a routine sample, it can let only one or two stat samples go ahead of the next routine one.

## Rubric
1. With strict priority, a routine sample is taken only when no stat sample is waiting at that moment; while stat samples keep arriving faster than the analyser runs them, the stat queue never empties and routine samples starve, even though nothing is blocked.
2. The fix bounds the priority: count the stat samples run since the last routine one, and once there are 3, take a waiting routine sample first (non-blocking), then fall back to the priority `select`; every routine sample resets the count.
3. A single `select` over both channels avoids starvation only by giving up the priority (Go picks among ready cases at random), so it doesn't meet the requirement that stat samples go first.
