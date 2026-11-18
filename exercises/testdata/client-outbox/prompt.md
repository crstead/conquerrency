In a chat server, one hub goroutine sends every message to every connected client. Each client gets an `Outbox`: the hub sends into it, and the client's connection writer receives from it at whatever speed the network allows.

One slow client must never hold up the hub, and so every other client. `Outbox` should queue whatever its client isn't ready for, deliver every message in order, and close its output once the hub has closed the input and everything queued has been delivered. While it has nothing it can do it should block, not burn CPU.

As written, the hub stalls once a client falls 16 messages behind. Fix `Outbox`, keeping a single goroutine.

Your workspace has `outbox.go` and an example test. `/check` runs it with the race detector, many times, with leak detection and a deadlock timeout, plus hidden tests.
