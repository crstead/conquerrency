`time.After(maxWait)` is evaluated each time the `select` is entered, so every pass round the loop makes a new one-second timer. The loop goes round once per ping. So the timeout case means "a second has passed with no new ping", not "the batch has waited a second".

The van pings every 400ms, so a new ping always arrives before the latest timer runs out, and the timeout never fires. The batch only grows: 15 pings is far short of `maxBatch`, so that doesn't send it either. Only the end of input does: the channel is closed at 6s and `forward` sends everything at once. It prints one line:

```
sent 15 pings at 6s
```

The first position reaches the map 6 seconds after the van reported it, and every other one is late too. Had the van kept driving all night, the map wouldn't have shown it moving at all until the gateway shut down. That's a debounce (wait for quiet, then act), not a batch with a maximum wait. The two differ exactly when input is steady but slow, which is the quiet-night case.

`maxWait` is a limit on the age of the oldest ping in the batch, so its clock has to start with the batch's first ping and not restart with later ones. One timer, started when a batch gets its first ping and stopped when the batch is sent early:

```go
t := time.NewTimer(maxWait)
t.Stop()
defer t.Stop()
var batch []Ping
for {
	select {
	case p, ok := <-pings:
		if !ok { ... send what's left, return ... }
		batch = append(batch, p)
		if len(batch) == 1 {
			t.Reset(maxWait)
		}
		if len(batch) == maxBatch {
			t.Stop()
			send(batch)
			batch = nil
		}
	case <-t.C:
		send(batch)
		batch = nil
	}
}
```

(A deadline variable works too: set it when the batch gets its first ping, and `select` on a timer for the time left.) Now pings 0s, 0.4s and 0.8s go at 1s; the next batch starts at 1.2s and goes at 2.2s, and so on. It prints `sent 3 pings at 1s`, then at 2.2s, 3.4s, 4.6s and 5.8s, and at 6s nothing is left. No position is more than a second old on the map.

## Answer
It prints `sent 15 pings at 6s`: the first position reaches the map 6 seconds after the van sent it.

- `time.After(maxWait)` makes a new timer every time round the loop, which is every ping. So it only fires after a second with no ping at all, and with pings every 400ms it never does; 15 pings don't fill a batch either, so everything waits for the channel to close.
- `maxWait` limits the gap between pings (a debounce), not how long a ping waits in the batch.
- Fix: one timer, started (`Reset`) with the batch's first ping and stopped when the batch is sent for being full. Then it prints `sent 3 pings at 1s`, `at 2.2s`, `at 3.4s`, `at 4.6s` and `at 5.8s`.

## Rubric
1. It prints one line, `sent 15 pings at 6s`, so the first position is 6 seconds stale.
2. `time.After` in the `select` makes a fresh timer each time round the loop, so the wait restarts with every ping and never runs out while pings come less than a second apart: `maxWait` limits the quiet between pings (a debounce), not a ping's wait in the batch.
3. Fix: start one timer with each batch's first ping (and stop it when the batch is sent full), so a batch goes `maxWait` after its first ping: five batches of 3, at 1s, 2.2s, 3.4s, 4.6s and 5.8s.
