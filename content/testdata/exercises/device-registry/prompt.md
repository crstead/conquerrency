A smart-home hub keeps a `Registry` of where each device last checked in from, so it can reach them. The map is owned by one goroutine, and the hub's request handlers call `CheckIn` and `Lookup` on it.

## Your task
At shutdown, request handlers that are still running when `Close` is called hang forever, and the hub never exits. Fix `Registry` so it meets the requirements below, keeping the owner goroutine.

## Requirements
- `CheckIn` and `Lookup` are called from many goroutines at once, and handlers may still be calling them while `Close` runs and after it has returned.
- `Lookup` returns the address a device last checked in from, or `ErrNotFound`.
- **Once the registry is closed, `CheckIn` and `Lookup` return `ErrClosed` straight away**; a call made while `Close` is running either completes normally or returns `ErrClosed`. No call ever blocks forever.
- `Close` is called once, and returns once the owner goroutine has stopped.
- Only the owner goroutine touches the map.
