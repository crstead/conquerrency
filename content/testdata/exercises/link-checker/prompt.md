Before a docs site is published, `CheckAll` requests every link on it with `check` and reports each one's HTTP status. The site's server can only take a few requests at a time, so the checks run in a fixed pool of `workers` goroutines.

## Your task
Users report that ranging over the statuses never ends, although every link's status arrives. Fix `CheckAll` so it meets the requirements below.

## Requirements
- `CheckAll` returns its channel at once. `workers` is at least 1.
- Every link is checked exactly once, by a pool of `workers` goroutines: **never more than `workers` checks run at once**, and while links are waiting to be checked, `workers` checks are running.
- Each link's `Status` is sent as soon as its check finishes.
- The channel is closed right after the last `Status`, so the caller can `range` over it and gets one `Status` per link. With no links, it is simply closed and empty.
- Once the caller has received every `Status`, nothing `CheckAll` started is left running.
