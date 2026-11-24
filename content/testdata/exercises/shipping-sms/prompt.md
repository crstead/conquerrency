An online shop texts each customer when their parcel ships. After the evening dispatch run, `SendAll` sends the day's texts through an SMS provider, using a few workers so a slow send doesn't hold up the rest. The provider allows at most `perSecond` texts in any one second, and blocks the account for the night if it gets more.

## Your task
The provider blocked the account on the first evening: `SendAll` sends far more than `perSecond` texts a second, as the example test shows. Fix it so it meets the requirements below.

## Requirements
- Every message is sent once, by a pool of `workers` goroutines.
- **At most `perSecond` texts are sent in any span of one second**, counted from when each send starts, however long the sends take.
- Texts go out as fast as that allows: with a limit of 5 and sends that take no time, 20 texts start at 0s, 1s, 2s and 3s, five at a time.
- A text that fails isn't sent again; `SendAll` returns an error that wraps every failure.
- Once `ctx` is done, `SendAll` returns straight away with an error that `errors.Is` `ctx.Err()`, and no more texts are sent.
