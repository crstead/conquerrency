Write `Tee(done, in)`: it returns two unbuffered channels and starts one goroutine that sends every value from `in` on both of them, in order.

- Each value goes to both outputs before the next is taken from `in`, in whichever order the two consumers are ready: a consumer reading the second output first mustn't be kept waiting on the first. Use a `select` over both sends, and set each output's variable to `nil` once it has had the value, so its case drops out.
- When `in` is closed, close both outputs and end.
- When `done` is closed, close both outputs and end, whatever the goroutine is waiting on: the next value from `in` (which may never come), or a consumer (who may never read). Nobody sends on `done`; it is only ever closed.
- One goroutine for the lifetime of the tee; no goroutine per value, no `sync`.
