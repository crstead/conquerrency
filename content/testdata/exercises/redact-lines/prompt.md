A support tool streams application logs to a viewer, and one stage of its pipeline, `Redact`, hides customers' email addresses on the way. The log can be a live tail that never ends; the viewer cancels its context when the user closes it.

## Your task
The example test fails: when the viewer stops reading and cancels, `Redact`'s goroutine is left behind. Fix `Redact` so it meets the requirements below.

## Requirements
- `Redact` returns its channel at once, and passes on every line from `in`, in order, redacted.
- The channel is closed once `in` is closed.
- **Once `ctx` is done, `Redact` stops and closes its channel straight away**, even if `in` stays open with nothing more on it, and even if nobody reads the channel any more.
