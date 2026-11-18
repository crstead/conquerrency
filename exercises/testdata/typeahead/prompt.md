## What it should do
A search box shows suggestions as you type. `Suggest` asks every `Source` (history, contacts, a dictionary and so on) for suggestions for a prefix; each source returns a list of suggestions all at once, and some are slow.

- All the sources are asked at the same time.
- `Suggest` returns the first `n` suggestions to arrive, and `nil`, as soon as it has `n`, without waiting for slower sources. A source's own suggestions arrive in the order it listed them, and none is skipped.
- If the sources run out before `n`, it returns every suggestion, and `nil`.
- If `ctx` is done first, it returns what it has so far (possibly nothing) with `ctx.Err()`, straight away.
- **Once every source has finished, nothing `Suggest` started is left behind**, whichever way it returned and however many times it is called.

## What goes wrong
The example test fails, even though `Suggest` returns the right suggestions at the right time.

## Your task
Fix `Suggest`, keeping the sources running at the same time.
