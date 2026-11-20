After the deploy tool starts a new version of a service, `WaitReady` polls the service's health check until it reports healthy, so traffic is only switched over once it is up.

## Your task
Users report that a deploy whose service never comes up hangs instead of giving up after `timeout`. Fix `WaitReady` so it meets the requirements below.

## Requirements
- `healthy` is called once straight away, then once every `interval`.
- As soon as a call reports true, `WaitReady` returns nil.
- **`WaitReady` gives up with `ErrNotReady` exactly `timeout` after it was called**, if no call has reported true by then, whether or not `timeout` is a multiple of `interval`. A service that is down for good mustn't keep a deploy waiting any longer.
- No more health checks happen once `WaitReady` has returned.
