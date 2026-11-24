A broker's market data service passes order book updates from the exchange on to its customers' trading terminals. A `Feed` takes each update from the exchange connection and passes it on to every connected terminal. A terminal that falls too far behind is cut off: it reconnects and fetches a fresh snapshot of the order book, which is much better than trading on stale prices.

## Your task
The example test fails: terminals sometimes show updates out of order. Under load the service also builds up goroutines, and it crashes with "send on closed channel" when a terminal logs off. Fix `Feed` so it meets the requirements below.

## Requirements
- `Publish` is called from the exchange connection, one update at a time; `Subscribe` and disconnecting are called from many goroutines, at any time.
- **`Publish` never waits for a terminal.**
- A terminal gets the updates published while it's connected, in the order they were published.
- **A terminal whose buffer is full when an update arrives is cut off**: it gets nothing more, and its channel is closed after the updates already in it.
- Disconnecting stops deliveries and closes the terminal's channel. It's harmless after the terminal has been cut off, and when called twice. Nothing `Feed` starts is left running.
