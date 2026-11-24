A parcel courier passes its tracking events (every scan, from collection to delivery) on to its partners' integrations: online shops, the customer app, the returns service. A `Hub` takes each event from the scanning system and passes it on to every subscribed partner. Partners' integrations are sometimes briefly slow, so one whose buffer is full gets a short grace period to make room before it misses an event.

## Your task
There is a bug in `Hub`. Fix it so it meets the requirements below.

## Requirements
- `Publish` is called by the scanning system, one event at a time. `Subscribe` and unsubscribing are called from many goroutines at any time, including while `Publish` is running.
- A partner gets the events published while it's subscribed, in order. If its buffer is full, it has up to the grace period to make room; if it doesn't, it misses that event.
- **A slow partner never delays the others: a partner with room in its buffer gets each event as soon as it's published**, and `Publish` returns within the grace period, whatever the partners do.
- **Unsubscribing returns straight away, even during a `Publish`.** It stops deliveries and closes the partner's channel; calling it twice is harmless.
- Nothing ever panics, and nothing `Hub` starts is left running.
