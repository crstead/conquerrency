A hospital lab has one blood analyser. Samples reach it through a `Router`: urgent ("stat") samples from the emergency department arrive on one channel, and routine samples from the wards and clinics on another. The analyser's goroutine calls `Next` each time it is ready for another sample. Stat samples must go first, since a patient may be waiting on the result.

## Your task
On busy evenings, when the emergency department sends a steady stream of stat samples, routine samples sit in the queue for hours, and some clinics' results come back the next day. Fix `Next` so it meets the requirements below.

## Requirements
- When both kinds are waiting, stat samples go first, **but once 3 stat samples have run in a row, the next sample is a routine one if any is waiting.** After a routine sample, up to 3 stat samples can again go ahead of the routine queue.
- If only one kind is waiting, `Next` returns that kind at once.
- If nothing is waiting, `Next` waits, without using CPU, and returns the first sample to arrive, of either kind.
- Only the analyser's one goroutine calls `Next`.
