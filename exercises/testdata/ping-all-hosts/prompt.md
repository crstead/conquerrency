## What it should do
`PingAll` checks the round-trip time to a list of hosts, calling `ping` once for each.

- `PingAll` returns its channel at once, and pings every host at the same time.
- Each host's `Result` (its name and the time `ping` returned) is sent on the channel as soon as that host's ping finishes, so faster hosts arrive first.
- **The channel is closed right after the last `Result`**, so the caller can `range` over it and gets one `Result` per host.
- With no hosts, the channel is simply closed and empty.

## What goes wrong
Ranging over the channel never ends.

## Your task
Fix `PingAll` so it does everything its comment promises.
