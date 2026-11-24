Write `Next(high, low)`: it receives one value, from `high` whenever `high` has one ready, and otherwise from whichever channel gets a value first.

- If `high` has a value ready, return it, even when `low` has values ready too: a single `select` over both picks at random, so check `high` on its own first, with a non-blocking `select`.
- If `high` has nothing ready, block in one `select` on both channels and return the first value to arrive, from either.
- No loops and no polling: one non-blocking look at `high`, then one blocking `select`.
- In this Drill neither channel is nil or closed.
