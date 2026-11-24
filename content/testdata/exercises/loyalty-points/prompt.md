A coffee-shop chain's app gives customers loyalty points for every purchase. Each checkout calls `Award` on a shared `Client`, which sends the award to the points service and retries with backoff when the service fails, so that a struggling service isn't hammered.

## Your task
After a one-second blip in the points service at the morning rush, some customers' points took minutes to appear, as the example test shows. Fix the `Client` so it meets the requirements below.

## Requirements
- `Award` is called from many goroutines at once.
- An award is sent up to `tries` times. Before each retry it waits: `base` before the second try, then twice the previous wait each time, up to `maxDelay`. With every try failing, an award is sent at 0s, 1s, 3s and 7s.
- **Each award's waits depend only on its own failures**: how many other awards are failing or retrying at the same time makes no difference.
- If every try fails, `Award` returns at once with an error that wraps the last failure. Once `ctx` is done, it returns `ctx.Err()` straight away, without another try.
