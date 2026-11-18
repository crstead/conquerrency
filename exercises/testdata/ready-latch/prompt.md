## What it should do
A `Latch` lets any number of goroutines wait until something has happened, such as a server finishing start-up. `Open` releases every waiter, and the latch stays open afterwards.

## What goes wrong
The example test never finishes.

## Your task
Fix `Latch` so it does everything its comments promise.
