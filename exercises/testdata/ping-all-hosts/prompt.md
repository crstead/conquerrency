## What it should do
`PingAll` pings every host at the same time and sends each host's result on one channel **as soon as that ping finishes**.

The channel is closed after the last result, so callers can simply `range` over it.

## What goes wrong
Ranging over the channel never ends.

## Your task
Fix `PingAll` so it does everything its comment promises.
