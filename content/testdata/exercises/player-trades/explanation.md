`Swap` locks `p`, then, after a market lookup, `q`. Which player is `p` depends on who started the trade. When alice starts a trade with bob and bob starts one with alice at the same moment:

- alice's trade locks alice and calls `Value`;
- bob's trade locks bob and calls `Value`;
- alice's trade then waits for bob's mutex, and bob's waits for alice's.

Each holds the lock the other needs, and neither will let go until it gets the other one. Both wait for ever. Every later trade involving alice or bob then waits on those mutexes too, which is the freeze users see. The slow `Value` call between the two locks makes it likely, but even without it the window is there.

A deadlock like this needs a cycle: some goroutine waits for a lock held by a second, which waits for one held by a third, and so on, back round to the first. With two locks at a time, the simplest way to rule out cycles is to give all the locks one order and always take them in that order. Here the players have unique IDs, so lock the lower ID first:

```go
first, second := p, q
if q.ID < p.ID {
	first, second = q, p
}
first.mu.Lock()
defer first.mu.Unlock()
second.mu.Lock()
defer second.mu.Unlock()
```

Now both of alice and bob's trades go for alice's mutex first. One gets it, and the other waits without holding anything, so the first finishes and the second goes ahead. The same holds for rings of three or more players: no one can hold a higher-ID lock while waiting for a lower one.

Two details:

- The `p == q` check must come before locking, since locking the same mutex twice waits for ever. The starter already has it.
- The prices don't depend on the bags, so the `Value` calls can move before the locks. The fix doesn't need this, but holding a lock across a slow call makes every trade with those players wait for the market service.

Tempting fixes that fail:

- Moving the `Value` calls before the locks but still locking `p` then `q`. The freezes get rarer, since nothing slow sits between the two `Lock` calls any more, but two opposite trades can still each take their first lock before either takes its second, and then they wait for each other as before. The window is narrower, not gone.

- Never holding both locks: check and update `p` under its lock, then `q` under its own. Nothing can deadlock, but the trade is no longer atomic. Two trades can both see alice's single sword before either takes it, and both give it away.
- One mutex for the whole desk. It's safe, but every trade in the game waits for every other, including their market lookups.

## Rubric
1. Two trades between the same players in opposite directions lock them in opposite orders: each holds one player's mutex and waits for the other's, so both wait for ever (and every later trade with those players hangs on the same mutexes).
2. The fix is a consistent lock order, such as always locking the player with the lower ID first, so no cycle of waiting can form.
3. Both players must stay locked for the whole check and update to keep the trade atomic; dropping one lock before taking the other avoids the deadlock but lets two trades spend the same item, and one global lock makes unrelated trades wait for each other.
