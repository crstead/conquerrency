When several cases of a `select` are ready, Go picks one of them uniformly at random. Here both are ready on every iteration until the halt is taken: there are queued ticks, and the halt has been sent into its buffer. So each time round the halt has a one-in-two chance. Half the runs stop without checking a tick, a quarter after one, an eighth after two, and so on: on average one tick, and more than a few dozen essentially never. It prints something like `halted after checking 2 ticks; 998 still queued`, with a small number that changes from run to run.

The order of the cases makes no difference; `select` doesn't try them top to bottom. The random choice is there precisely so that a busy channel can't starve the others: whichever case is ready, every ready case has the same chance each time.

The colleague's version throws that away. The first `select` takes a tick whenever one is ready, and the halt is looked at only when the tick queue is empty at that moment. In this run that means all 1,000 ticks are checked first, and it prints `halted after checking 1000 ticks; 0 still queued`. On a busy day, when ticks arrive faster than the engine checks them, the queue is never empty, so the kill switch is never seen at all while the market is busy, which is exactly when it matters. Nothing is blocked; one channel is simply never chosen. That is starvation, built in by a priority scheme pointing the wrong way.

What the desk wants is priority for the halt: a non-blocking look at `halt` first, every time round, then a blocking `select` on both so that a press while waiting for a tick is still seen:

```go
for {
	select {
	case <-halt:
		return checked
	default:
	}
	select {
	case t := <-ticks:
		checkLimits(t)
		checked++
	case <-halt:
		return checked
	}
}
```

This stops without checking any tick here. Giving the halt strict priority is safe because it's sent once: it can't keep the ticks from being checked. Strict priority for a channel that can stay busy, like the tick feed, is what starves.

## Answer
- It checks only a few ticks, typically 0 to 3 (one on average), a different number on each run: both cases are ready every time round, and `select` picks among ready cases uniformly at random, so the halt has a 1-in-2 chance on each iteration. Putting the `halt` case first changes nothing: `select` ignores the order of its cases.
- With ticks first, the halt is looked at only when no tick is ready, so here it checks all 1,000 ticks before stopping; on a busy day, with ticks always queued, the kill switch is never seen: the busy channel starves the other.
- To make the halt win, look at `halt` alone first with a non-blocking `select` (`default` falls through), then block in a `select` on both `ticks` and `halt`, every time round. Strict priority is fine for the halt, which is sent once; it's priority for the always-busy feed that starves.

## Rubric
1. It checks only a few ticks (one on average, varying from run to run), because `select` chooses uniformly at random among ready cases; the order of the cases makes no difference.
2. Taking ticks first, with the halt only considered when no tick is ready, means the halt waits until the queue is empty: all 1,000 here, and never on a busy day when ticks keep arriving; the kill switch starves.
3. To give the halt priority: a non-blocking `select` on `halt` alone first, then a blocking `select` on both (still including `halt`), each time round.
