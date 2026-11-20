A web service's request handlers get database connections from a `Pool`, which reuses connections that are put back and never has more than `max` open, so the database isn't overwhelmed. Opening a new connection (`dial`) can take seconds when the database is busy.

## Your task
There is a bug in `Pool`. Fix it so it meets the requirements below.

## Requirements
- **There are never more than `max` connections open or being dialled.**
- `Get` returns an idle connection if there is one; otherwise it dials, if fewer than `max` are open; otherwise it waits until a connection is put back and returns that one, as soon as it is.
- **While a `dial` is in progress, `Put`, `Stats` and any `Get` that an idle connection can serve don't wait for it.**
- A failed dial returns its error and doesn't count as open; a `Get` that was waiting may then dial instead.
- `Put` never blocks, whether or not a `Get` is waiting, and a waiting `Get` doesn't use CPU while it waits.
