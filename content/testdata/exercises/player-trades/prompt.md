In an online game, players swap items with each other through a `Desk`. Each player's inventory has its own mutex, so trades between different players can happen at the same time, and the desk checks every trade against market prices to stop scams.

## Your task
Users report that the trading service sometimes freezes: a trade never completes, and from then on every trade involving either of its two players hangs too. It seems to happen when two players start trading with each other at about the same moment. Fix `Swap` so it meets the requirements below.

## Requirements
- **`Swap` never hangs**, however many trades run at once, between whichever players, in either direction.
- A trade happens entirely or not at all: an item is never in two bags at once, and never lost.
- Trades between different players don't wait for each other.
- The errors stay as they are: `ErrSelfTrade`, `ErrMissing` if either player lacks the item, and `ErrUnfair` if what `p` gets is worth less than half of what it gives.
