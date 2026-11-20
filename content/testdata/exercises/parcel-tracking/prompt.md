A shop's order page shows a parcel's tracking status live. `Watch` polls the carrier with `status` every `every` and streams each new status on a channel until the page's context is cancelled.

## Your task
The example test fails: after the page cancels and stops reading, something `Watch` started is left behind. Fix `Watch` so it meets the requirements below.

## Requirements
- `Watch` returns its channel at once. It polls `status` every `every`, the first time one interval after it is called.
- Each status that differs from the one before is sent once, in order; a repeated status isn't sent again.
- **Once `ctx` is done, `Watch` stops polling and closes the channel straight away**, without waiting for the next poll, whether or not anyone is still reading.
- Once the channel is closed, nothing `Watch` started is left behind.
