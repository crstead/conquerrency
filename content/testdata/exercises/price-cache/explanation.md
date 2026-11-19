Every map access in the starter happens with the mutex held, so there is no data race, and the race detector reports nothing.

The bug is in what happens between the locked steps. `Price` checks the map, releases the lock, fetches, and only later locks again to store.

Five goroutines asking for `lamp` at the same time all check before any of them has stored, all see a miss, and all call the pricing service: the example test sees 5 calls instead of 1.

This is a check-then-act race. Each step is safe on its own, but the decision ("it's missing, so fetch it") is based on a state that can change before the action completes.

Locking each access separately can't fix that; the lock has to be held from the check through to the store, so that "check, fetch, store" is one critical section.

Then the first caller fetches while the rest wait on the mutex, and when they get it the price is already in the map.

Tempting fixes that fail:

- Checking the map again just before storing. The first price stored wins, but every caller that missed has already called the pricing service by then.
- A `sync.RWMutex` with a read lock for the lookup and a write lock for the store. It's still two separate critical sections with the fetch in the gap between them.

Holding one lock across the fetch makes callers for other skus wait too, which the comment allows. To fetch different skus in parallel and still fetch each one once, record which skus have a fetch in progress, and have later callers for the same sku wait for that fetch to finish (this is what `golang.org/x/sync/singleflight` does).

## Rubric
1. Each map access is locked, so there is no data race, but the lock is released between the miss and the store, so several goroutines can all miss the same sku and all fetch it.
2. The check, the fetch and the store must be one critical section: hold the lock from the lookup until the price is stored, so later callers wait and then find it in the map.
3. Re-checking before the store, or a read lock for the lookup and a write lock for the store, still leaves the fetch outside the lock, so every caller that missed still fetches.
