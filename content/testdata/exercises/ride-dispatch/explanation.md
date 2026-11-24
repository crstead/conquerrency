Eli's app reads two offers and stops reading while it saves his earnings. The hub carries on: offer 3 goes into the one free slot of Eli's buffer, and at offer 4 the hub blocks in `d.send <- o`, waiting for room. Eli's app will never read again; it's about to disconnect. When it calls `Disconnect`, `h.unregister <- d` needs the hub to receive, but the hub is stuck in the send inside its `offers` case and isn't in its `select` any more. The hub waits for Eli, and Eli waits for the hub.

Everything else follows. The dispatcher blocks sending offer 5 on `h.offers`. The other four drivers' apps have read everything they were sent and wait for more. `main` waits for them all in `wg.Wait`. Every goroutine is blocked, so the program dies with `fatal error: all goroutines are asleep - deadlock!` and prints nothing. In production, with HTTP servers and timers still running, the runtime wouldn't notice: dispatch would simply stop for every driver, because one driver went off shift.

An owner goroutine has no mutex to deadlock on, but it's still a single point everyone waits on: while it waits on one subscriber, it serves no one. Disconnecting doesn't help, because the request to disconnect is just another message the stuck owner can't receive.

A buffered `unregister` lets Eli's app hand over its `Disconnect` and exit, but the hub is still blocked in `d.send <- o` to a channel nobody will ever read. It never gets back to its `select` to see the disconnect, and the dispatcher, the other drivers and `main` are stuck exactly as before. The buffer only removes the one goroutine that wasn't the problem.

The fix is that the owner never blocks on a subscriber. Send with a `select`, and when a driver's buffer is full, treat that driver as gone. This is what the well-known gorilla/websocket chat hub does:

```go
for d := range drivers {
	select {
	case d.send <- o:
	default:
		delete(drivers, d)
		close(d.send)
	}
}
```

The `if drivers[d]` check in the `unregister` case already makes a later `Disconnect` from a driver who was cut off harmless, so the channel isn't closed twice. A driver whose app is merely slow gets cut off too: its channel closes after the offers already in its buffer, and the app has to reconnect. That's the price of keeping dispatch moving for everyone. A larger buffer per driver makes it rarer for an app that's only briefly slow; dropping the offer instead of disconnecting is the other common policy.

## Answer
It deadlocks: `fatal error: all goroutines are asleep - deadlock!`, with nothing printed.

- After two offers Eli's app stops reading; offer 3 fills his buffer, and the hub blocks sending him offer 4.
- His `Disconnect` sends on `unregister`, but the hub is stuck in that send and can't receive it: the hub waits for Eli and Eli waits for the hub.
- The dispatcher blocks sending the next offer, the other apps wait for offers, and `main` waits in `wg.Wait`: every goroutine is blocked.
- Disconnecting can't help, because it's a message to the owner, which is blocked on the departing driver.
- A buffered `unregister` lets Eli's goroutine exit, but the hub is still blocked sending to him, so everything else is still stuck.
- Fix: the hub never blocks on a driver. A `select` with `default` that, when a driver's buffer is full, removes it and closes its channel (a later `Disconnect` is harmless thanks to the `drivers[d]` check). A merely slow app is then cut off too and has to reconnect.

## Rubric
1. It deadlocks with nothing printed: the hub blocks sending an offer to Eli, whose app has stopped reading, and Eli's `Disconnect` waits for the hub to receive it, so each waits for the other, and the dispatcher, the other apps and `main` all end up blocked.
2. With an owner goroutine, waiting on one subscriber means serving no one: the disconnect is just another message the blocked owner can't receive.
3. A buffered `unregister` doesn't fix it: Eli's goroutine can exit, but the hub stays blocked on a send nobody will receive.
4. Fix: the owner never blocks on a subscriber: a non-blocking send, and on a full buffer remove the driver and close its channel (unregistering later is harmless); a slow app is cut off and must reconnect, or the offer is dropped instead.
