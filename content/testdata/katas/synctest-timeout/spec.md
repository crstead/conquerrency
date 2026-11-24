Write `CheckTimeout(t, call)`, a reusable test helper that checks an implementation of `Call` keeps its contract, and reports every way it doesn't with `t.Errorf` (or `t.Fatalf`). It is called inside a `synctest.Test` bubble, so time is the bubble's fake clock. With `d` = 5s it must check, exactly:

- An `op` that returns nil after 1s: `call` returns nil after exactly 1s.
- An `op` that returns an error of yours after 2s: `call` returns an error that `errors.Is` it, after exactly 2s.
- An `op` that waits for its context to be done: `call` returns after exactly 5s with an error that `errors.Is` `context.DeadlineExceeded`, and the `op`'s context was done at exactly 5s.

`CheckTimeout` must pass for any correct `Call`, whether or not it waits for `op` to return after the timeout. Measure with `time.Now` and `time.Since`; nothing should take real time. An `op` must never wait longer than an hour (a faulty `call` may never cancel it), and `CheckTimeout` returns only once every `op` it started has returned.
