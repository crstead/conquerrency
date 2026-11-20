An online furniture shop reserves stock at checkout. A `Store` keeps the stock levels in one owner goroutine, which journals every change to disk before answering. Checkout pages call `Reserve` with a deadline, and give up if it passes.

## Your task
There is a bug in `Store`. Fix it so it meets the requirements below, keeping the owner goroutine.

## Requirements
- `Reserve` and `Left` are called from many goroutines at once. No unit is ever reserved twice, and every reservation is journaled before `Reserve` reports it.
- `Reserve` takes `n` units and returns how many are left, or returns `ErrOutOfStock` and takes nothing if fewer than `n` are left.
- **If `ctx` is done before the answer arrives, the call returns `ctx.Err()` straight away.** The reservation may or may not have been made.
- No caller, whatever it does, can stop the store from serving the others.
- After `Close`, calls return `ErrClosed`. When `Close` returns, nothing the store started is still running.
