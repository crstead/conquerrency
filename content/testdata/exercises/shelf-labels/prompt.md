A supermarket's shelves have electronic price labels. In each store a gateway keeps a connection to head office's pricing server and pushes price changes to the labels as they come in. `Keep` keeps the gateway connected: if the connection drops it dials again, and if the server can't be reached it backs off, so that a few hundred stores don't hammer a server that's struggling.

## Your task
Since last week's long outage of the pricing server, stores' labels sometimes go a whole minute without updates when the connection blips, as the example test shows. Fix `Keep` so it meets the requirements below.

## Requirements
- A dropped connection is dialled again at once.
- A failed dial is tried again after a wait: `base` after the first failure in a row, then twice the wait before, up to `maxDelay`. After 8 failures in a row the waits so far are 1s, 2s, 4s, 8s, 16s, 32s, 1m and 1m.
- **However long earlier outages lasted, each outage's waits start again from `base`.**
- Once `ctx` is done, `Keep` returns `ctx.Err()` straight away, whether it's connected, dialling or waiting.
