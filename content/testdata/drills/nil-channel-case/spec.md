Write `Merge(a, b)`: it returns an unbuffered output channel and starts one goroutine that forwards every value from `a` and from `b` to it, as each arrives, then closes the output once both inputs are closed.

- A single goroutine with one `select` loop over `a` and `b`; no `sync`, no goroutine per input.
- Detect each input's close with `v, ok`. When one input closes, set that channel variable to `nil`: a receive from a nil channel never proceeds, so its case drops out of the `select` and the loop waits on the other input alone instead of spinning on the closed one.
- Close the output, and let the goroutine end, once both are closed. Either input may close first, or be closed from the start.
