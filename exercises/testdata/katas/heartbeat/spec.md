Write `Work(ctx, interval, in, do)`: it starts one worker goroutine and returns at once with two channels, `beats` and `results`. The worker receives each job from `in` and sends `do(job)` on `results`, one job at a time, in order; and every `interval` (first at `interval`, then `2*interval`, …) it sends a heartbeat on `beats`.

- Make `beats` with a buffer of 1, and send each heartbeat without blocking: if the buffer is already full (nobody has taken the last beat), drop the new one. A slow or absent listener must never hold up the worker.
- `results` is unbuffered. The worker keeps beating while it waits for a job and while it waits for its result to be taken, so its loop and its send of each result are both `select`s that include the ticker. While `do` itself runs, no beats are sent: a worker stuck in `do` goes quiet, which is what the beats are for.
- Use one `time.NewTicker(interval)`, stopped when the worker exits.
- The worker exits, closing both channels, once `in` is closed (after its last result has been taken), or as soon as `ctx` is done, even while it waits to send a result.
