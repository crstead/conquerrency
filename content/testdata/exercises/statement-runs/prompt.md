A bank renders its customers' monthly PDF statements in a service that runs on Kubernetes. `Renderer.Start` renders one account's statement in a goroutine of its own. On a rolling deploy, the old pod gets SIGTERM and a grace period; it calls `Shutdown` with a context that runs out a little before the grace period does, because after that the pod is killed mid-write.

## Your task
During deploys `Shutdown` sometimes never returns: a render that hangs on the storage service keeps it waiting long after the grace period, and the pod is killed. Fix `Renderer` so it meets the requirements below.

## Requirements
- `Start` renders each statement in a goroutine of its own, under the renderer's job context; it returns `ErrClosed` once `Shutdown` has been called.
- `Shutdown` lets the renders in progress finish: while `ctx` isn't done, their context is not cancelled. It returns nil as soon as they have all finished, or at once if none are running.
- **If `ctx` is done before they finish, `Shutdown` cancels the renders' context, waits for them to return and returns `ctx.Err()`.** If `ctx` is already done, that happens at once.
- When `Shutdown` returns, no render is still running. `Shutdown` is called once.
