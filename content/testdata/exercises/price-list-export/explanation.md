`Export` takes the read lock, and then for each row calls `Price`, which takes the read lock again, a nested `RLock`. Each row's write to the partner takes 10ms.

- 0ms: `Export` holds its read lock. `Price("mug")` takes and releases a second one, and the row is written by 10ms: `mug,8.99`.
- 10ms: `Price("teapot")` does the same, and the row is being written until 20ms.
- 15ms: the pricing goroutine calls `SetPrice`, whose `Lock` waits for the read lock that `Export` still holds.
- 20ms: `teapot,24.50` is out, and `Export` calls `Price("tea-towel")`. Its `RLock` blocks.

The last step is the surprise. An `RWMutex` lets readers in together only while no writer is waiting. Once a goroutine has called `Lock`, new `RLock` calls wait until that writer has had its turn; otherwise a steady stream of readers could keep a writer out for ever. The documentation spells out the consequence: a goroutine mustn't take a read lock while it already holds one, because a writer may arrive between the two.

So `SetPrice` waits for `Export`'s outer read lock to be released, and `Export`'s inner `RLock` waits for `SetPrice` to finish. Neither can go on. Main is in `Price` inside `Export`, and the pricing goroutine is in `SetPrice`'s `Lock`. The runtime aborts with `fatal error: all goroutines are asleep - deadlock!` after the two rows. `export done` is never printed.

Without the price change, it never blocks: the nested read locks only wait when a writer is waiting. With a change at another moment, it depends on when. It deadlocks if the `Lock` comes while `Export` holds its outer read lock and before its last `Price` call; that's almost the whole export, since the rows take most of the time. If it comes before `Export` starts or after it's done, there's no deadlock. Here the timing (15ms, in the middle of the second row's write) makes it happen on every run. In production it would hang only some exports, whenever a price change landed mid-export.

Fix: don't take the lock twice. Under the one read lock, read the map directly, through an unexported helper that expects the lock to be held, or simply `c.prices[sku]`.

There is a second problem, and fixing it fixes the first too. `Export` holds the read lock across slow network writes, for the whole upload. Every `SetPrice` waits for the entire export, and while it waits, every new storefront `Price` call queues behind it. So one slow partner connection stalls the shop. Better to take the snapshot under the lock and do the I/O after releasing it:

```go
c.mu.RLock()
rows := make([]string, 0, len(c.skus))
for _, sku := range c.skus {
	p := c.prices[sku]
	rows = append(rows, fmt.Sprintf("%s,%d.%02d\n", sku, p/100, p%100))
}
c.mu.RUnlock()
for _, r := range rows {
	if _, err := io.WriteString(w, r); err != nil {
		return err
	}
}
```

The list is still a consistent snapshot, the lock is held only for as long as it takes to copy four prices, and with this version the program prints all four rows and `export done; mug now costs 699`.

## Answer
It prints `mug,8.99` and `teapot,24.50`, then crashes with `fatal error: all goroutines are asleep - deadlock!`.

- `Export` holds a read lock and takes another one in `Price` for each row. At 15ms, during the second row's write, `SetPrice` calls `Lock`, which waits for `Export`'s outer read lock.
- Once a writer is waiting, new `RLock` calls wait for it, so at 20ms `Price("tea-towel")` blocks: `Export` waits for the writer, and the writer waits for `Export`. Main is in `Price`, the pricing goroutine in `SetPrice`.
- Without a concurrent `SetPrice` it would never block; it deadlocks whenever a `Lock` arrives while `Export` holds its outer read lock and before its last `Price`, which here happens on every run.
- Fix: read `c.prices` directly under the single read lock (no nested `RLock`). Better still, copy the rows under the lock and do the slow writes after `RUnlock`, so price changes and storefront reads don't wait for the whole upload.

## Rubric
1. It prints two rows and then deadlocks (all goroutines asleep): `Export` is blocked in `Price`'s `RLock`, and the pricing goroutine is blocked in `SetPrice`'s `Lock`.
2. Once a writer is waiting on an `RWMutex`, new `RLock` calls wait behind it, so a read lock taken while holding one can block: the writer waits for `Export`'s outer read lock, and `Export`'s nested read lock waits for the writer.
3. It needs a `Lock` to arrive while `Export` holds the outer read lock and before a later nested `RLock`: without a concurrent price change it never blocks, and in production it would hang only some exports.
4. Fix: take the read lock once and read the map directly under it; and since the lock is held across slow writes (stalling price changes and, behind them, all readers), copy the rows under the lock and write after releasing it.
