A search box shows suggestions as you type. `Suggest` asks every `Source` (history, contacts, a dictionary and so on) for suggestions for a prefix; each source returns a list of suggestions all at once, and some are slow.

## Your task
There is a bug in `Suggest`. Fix it so it meets the requirements below, keeping the sources running at the same time.

## Requirements
- All the sources are asked at the same time.
- `Suggest` returns the first `n` suggestions to arrive, and `nil`, as soon as it has `n`, without waiting for slower sources. A source's own suggestions arrive in the order it listed them, and none is skipped.
- If the sources run out before `n`, it returns every suggestion, and `nil`.
- If `ctx` is done first, it returns what it has so far (possibly nothing) with `ctx.Err()`, straight away.
- **Once every source has finished, nothing `Suggest` started is left behind**, whichever way it returned and however many times it is called.
