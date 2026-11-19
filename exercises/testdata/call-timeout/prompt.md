`Call` runs a function `f` that might be slow, and waits at most a deadline `d` for its result.

## Your task
The example test fails, even though `Call` returns the right error at the right time. Fix `Call` so it meets the requirements below.

## Requirements
- If `f` returns before `d` has passed, `Call` returns its result and `nil` as soon as it has it.
- Otherwise `Call` returns `ErrTimeout` as soon as `d` has passed, without waiting for `f`; `f` may still be running.
- **Once every `f` has finished, nothing `Call` started is left behind**, however many calls timed out.
