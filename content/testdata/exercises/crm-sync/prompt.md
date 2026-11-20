A nightly job copies customer contacts into a CRM. `SyncAll` goes through the contacts page by page, pushing everyone on a page at the same time; each push has its own time limit and is retried after a short wait if it fails.

## Your task
Operators report that cancelling an import doesn't stop it: `SyncAll` carries on pushing contacts for a long time afterwards, as the example test shows. Fix it so it meets the requirements below.

## Requirements
- Pages are pushed one after another; the contacts on a page are pushed at the same time.
- Each push may take at most `pushTimeout`. A push that fails, including one that runs out of time, is tried again after `backoff`, up to `tries` pushes per contact; after that `SyncAll` returns an error that wraps the last failure.
- **Once `ctx` is done, `SyncAll` returns straight away** with an error that `errors.Is` `ctx.Err()`, whether it was pushing, waiting to retry or between pages. No push or retry starts after that.
- A deadline on `ctx` applies to every push: no push may outlive it.
