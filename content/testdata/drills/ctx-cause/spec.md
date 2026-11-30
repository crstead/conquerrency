Write a background `Job` whose context says *why* it was cancelled.

- `Start(parent, timeout, work)` runs `work(ctx)` in a goroutine of its own and returns a `*Job` at once. `ctx` is derived from `parent` and ends when `parent` does, when `timeout` passes (with cause `ErrTimeout`), or when `Stop(reason)` is called (with cause `reason`), whichever comes first.
- Build it from two layers: `context.WithCancelCause(parent)` for `Stop`, and under it `context.WithTimeoutCause(…, timeout, ErrTimeout)`. Release both once `work` returns. No timers of your own.
- `Wait()` blocks until `work` has returned, then returns its result: `nil` if `work` returned `nil`; otherwise, if `ctx` had ended by the time `work` returned, `context.Cause(ctx)` instead of `work`'s own error; otherwise `work`'s error as it is.
- So `Wait` returns `ErrTimeout` after the timeout, the `reason` passed to `Stop`, or the parent's own cause (`context.Canceled` if the parent was cancelled without one).
- `Stop` may be called any number of times, from any goroutine, before or after `work` returns; only the first call before `ctx` ends has any effect. `Wait` may be called more than once and always returns the same result.
