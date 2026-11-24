`delay` is declared once, before the loop, and only ever doubled. It is meant to describe the *current* outage: how many dials in a row have failed. But nothing sets it back when a dial succeeds, so it describes every outage since the gateway started. After the long outage it reached `maxDelay` and stayed there, so every later blip, however short, is followed by a full minute without a connection, and a minute of stale prices on the shelves.

Backoff state belongs to one run of failures. When the run ends (here, when a dial succeeds) the state must end with it:

```go
conn, err := dial(ctx)
if err == nil {
	delay = base
	conn.Serve(ctx)
	...
```

Now each outage waits 1s, 2s, 4s, … from its own first failure.

Tempting fix that fails:

- Declaring `delay := base` inside the loop. That resets it on every failed dial too, so it never grows at all: the gateway redials every second for the whole outage, which is exactly the hammering that backoff is there to prevent.

A long-lived connection often goes further: it resets the backoff only once a connection has stayed up for a while, so that a server that accepts and then drops every connection at once still gets backed off from. That isn't needed here, but it's the same idea: decide when a run of failures has ended, and reset there.

## Rubric
1. `delay` is never reset after a successful dial, so once a long outage has doubled it to `maxDelay`, every later failure waits the full minute.
2. Fix: set `delay = base` when a dial succeeds (the end of the run of failures), so each outage's waits start from `base`.
3. Resetting `delay` at the top of every pass of the loop is wrong: it resets after failures too, so it never backs off.
