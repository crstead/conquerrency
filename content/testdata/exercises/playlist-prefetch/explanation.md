`prefetch` is a queue of futures: for each track the feeder makes a one-slot channel that the track's download will eventually fill, and puts the channel itself on `pending`, in playlist order. The forwarder takes the channels off `pending` in that same order and waits on each one in turn (`<-file`), so it forwards `intro.mp3` first even if `aria` finished long before. The order comes from the order of the channels in `pending`, not from when the downloads finish, so it doesn't depend on the download times at all. The program prints the playlist in order:

```
[intro.mp3 overture.mp3 aria.mp3 march.mp3 finale.mp3 encore.mp3]
```

The comment's count is off by two, because `pending` isn't the only place a download can be while it runs. At the busiest moment, just after the start:

- `intro` is running, and its channel has been taken off `pending` by the forwarder, which is blocked in `<-file` waiting for it. It isn't in `pending` any more.
- `overture` and `aria` are running, and their channels fill `pending`'s two slots.
- `march` is running too: the feeder starts each download *before* putting its channel on `pending`, so it started `march` and then blocked on `pending <- file` because `pending` was full.

That's 4 downloads at once with `ahead = 2`, in general `ahead + 2`, and the program prints `at most 4 downloads at once`. It isn't a timing accident: within moments of the start the feeder has always got this far, and every download takes far longer than that.

To make `ahead` the real limit, every running download has to be counted somewhere that's bounded. Two ways:

- Put the channel on `pending` **before** starting the download, and give `pending` `ahead - 1` slots. A download then only starts once its channel has a place in the queue, and the running downloads are those in `pending` plus the one the forwarder is waiting for: `ahead - 1 + 1`. (With `ahead = 1`, `pending` is unbuffered and the downloads run one at a time, each starting as soon as the forwarder takes its channel.)
- Or keep the structure and add a semaphore of `ahead` slots: the feeder acquires a slot before starting each download, and the download releases it when it finishes.

Either way the order is still kept by `pending`, and the next tracks still download while the current one plays.

## Answer
It prints the files in playlist order, `[intro.mp3 overture.mp3 aria.mp3 march.mp3 finale.mp3 encore.mp3]`, then `at most 4 downloads at once`.

- The order is kept by the order of the per-track channels in `pending`: the forwarder takes them in playlist order and waits on each in turn, so different download times don't change it.
- With `ahead = 2`, 4 downloads run at once: one whose channel the forwarder has taken and is waiting on, two whose channels fill `pending`, and one more that the feeder started before blocking on the full `pending`. In general `ahead + 2`.
- Fix: put each channel on `pending` before starting its download and make `pending` hold `ahead - 1` (the forwarder holds the other), or acquire a semaphore of `ahead` slots before starting each download and release it when the download finishes.

## Rubric
1. The files are printed in playlist order, whatever the download times, because the forwarder takes the per-track channels off `pending` in playlist order and waits on each one in turn.
2. With `ahead = 2`, up to 4 downloads run at once, and the program prints `at most 4 downloads at once`.
3. The extra two: the download whose channel the forwarder has already taken off `pending` and is waiting on, and the download the feeder started before blocking on the full `pending`.
4. Fix: make every running download count against a bound of `ahead`, e.g. queue the channel before starting the download with `pending` holding `ahead - 1`, or a semaphore of `ahead` taken before each download starts and released when it finishes.
