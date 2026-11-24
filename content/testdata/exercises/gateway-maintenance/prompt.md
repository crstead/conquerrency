An online shop takes card payments through a payment gateway that announces maintenance windows on a status webhook, sometimes extending a window while it's in progress. During a window the gateway rejects every call, so the shop's `Client` holds calls back until the window ends, and checkout shows a "payments are paused" banner while `InMaintenance` is true. The team tests the client with `testing/synctest`, so that hour-long windows take no real time.

## Your task
There is a bug in `Client`. Fix it so it meets the requirements below.

## Requirements
- `Maintenance(d)` returns at once. From then until `d` later the gateway is down; if a window is already in progress, it is down until whichever of the two ends later.
- `Do` makes the call at once outside a window. During a window it waits, and makes the call **exactly when the window ends**.
- **If `ctx` is done while `Do` waits, it returns `ctx.Err()` at once**, without making the call.
- `InMaintenance` answers at once, whether or not calls are waiting: true during a window, false from the instant it ends.
- `Client`'s zero value is ready to use, and everything above can be tested in a `synctest` bubble, like the example test.
