## What it should do
In a chat server, one hub goroutine sends every message to every connected client. Each client gets an `Outbox`: the hub sends into its input channel `in`, and the client's connection writer receives from the channel `Outbox` returns, at whatever speed the network allows.

- **A send on `in` never waits for the client**, however far behind it falls (thousands of messages), so one slow client never holds up the hub and every other client.
- Every message sent on `in` is delivered to the client, in the order it was sent.
- After the hub closes `in`, messages still waiting are delivered, and then the output channel is closed. If nothing was sent, it is closed as soon as `in` is.
- `Outbox` runs a single goroutine, and while that goroutine has nothing it can do, it is blocked rather than using CPU.

## What goes wrong
The hub stalls once a client falls 16 messages behind.

## Your task
Fix `Outbox` so it does everything described above, keeping a single goroutine.
