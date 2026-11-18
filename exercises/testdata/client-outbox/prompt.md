## What it should do
In a chat server, one hub goroutine sends every message to every connected client. Each client gets an `Outbox`: the hub sends into it, and the client's connection writer receives from it at whatever speed the network allows.

One slow client never holds up the hub, and so every other client.

`Outbox` queues whatever its client isn't ready for, delivers every message in order, and closes its output once the hub has closed the input and everything queued has been delivered.

While it has nothing it can do it blocks, not burning CPU.

## What goes wrong
The hub stalls once a client falls 16 messages behind.

## Your task
Fix `Outbox` so it does everything described above, keeping a single goroutine.
