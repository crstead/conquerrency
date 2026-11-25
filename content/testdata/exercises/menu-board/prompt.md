A restaurant's tills take orders from a `Board` that holds the current menu. During service the kitchen marks dishes as sold out and the manager changes prices, while every till keeps reading the menu.

## Your task
On busy evenings the tills sometimes crash with `fatal error: concurrent map read and map write`, and the example test reports a data race. Fix `Board` so it meets the requirements below.

## Requirements
- `Current` and `Set` are called from many goroutines at once: all the tills read the menu while the kitchen and the manager change it.
- **A `Menu` returned by `Current` never changes afterwards.** A till takes the customer's order from it and prices the order from it, even if the menu changes in the meantime.
- Every `Set` is kept, even when several happen at once: the menu ends up with all of them, and its `Version` goes up by exactly 1 for each.
- `NewBoard` doesn't keep the caller's map; the caller may change it afterwards.
