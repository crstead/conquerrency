A property site stores its listing photos in a bucket copied to three regions. `Store.Get` reads a photo from the nearest copy, and if that hasn't answered within `HedgeAfter`, also asks the next nearest, and so on, taking whichever photo comes back first. When `Get` fails, the page shows a placeholder image instead.

## Your task
When all three regions were down for a minute yesterday, the pages didn't show placeholders: photo requests hung until the load balancer cut them off after 60 seconds, and the site stopped responding. Fix `Get` so it meets the requirements below.

## Requirements
- `Get` asks the first replica at once. Each time `HedgeAfter` passes without an answer, it also asks the next replica, while there is one. A replica that fails gets the next one asked straight away, without waiting for `HedgeAfter`.
- `Get` returns the first photo any replica returns, as soon as it has it, and the replicas still working are cancelled through their `ctx`.
- **If every replica fails, `Get` returns as soon as the last one has**, with an error wrapping each replica's error.
- If the caller's `ctx` is done first, `Get` returns at once with an error wrapping `ctx.Err()`.
- Nothing `Get` started is left behind once the replicas have returned. Each replica is asked at most once per `Get`, and there's always at least one.
