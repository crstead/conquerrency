## What it should do
`Call` runs a function that might be slow and returns its result, or gives up with `ErrTimeout` once the deadline has passed.

It returns **as soon as** either happens, and once the slow function eventually finishes, nothing `Call` started is left behind.

## What goes wrong
The example test fails, even though `Call` returns the right error at the right time.

## Your task
Fix `Call` so it does everything described above.
