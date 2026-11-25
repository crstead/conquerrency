An online furniture shop keeps its stock of one sofa model in a few warehouses. Lorries move sofas between them all day, and each move is recorded with `Move`. The shop's stock check calls `Report` throughout the day and compares the levels with what the warehouses count on their shelves.

## Your task
There is a bug in `Stock`. Fix it so it meets the requirements below.

## Requirements
- `Move`, `Level` and `Report` are called from many goroutines at once.
- `Move(from, to, n)` takes `n` sofas from one warehouse and adds them to another. If `from` has fewer than `n`, it returns `ErrShort` and changes nothing. A warehouse's level never goes below zero.
- Every `Move` that returns nil is kept.
- **`Report` gives the levels of all the warehouses at one moment**: each sofa is counted in exactly one warehouse, so the levels always add up to the shop's total stock.
- The set of warehouses is fixed by `New`. `Move` returns `ErrUnknown` for a warehouse that isn't in it.
