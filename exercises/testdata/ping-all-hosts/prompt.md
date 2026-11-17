`PingAll` pings every host at the same time and sends each host's result on one channel **as soon as that ping finishes**. The channel is closed after the last result, so callers can simply `range` over it.

As written, ranging over the channel never ends. Fix `PingAll` so it does everything its comment promises.

Your workspace has `ping.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
