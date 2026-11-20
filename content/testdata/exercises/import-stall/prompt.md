Customers upload contact lists to a CRM, and `Import` saves the records as they stream in over a channel. An upload whose connection hangs stops sending without closing the channel, and `Import` must notice that rather than wait for ever.

## Your task
Users report that big imports fail with `ErrStalled` partway through, even though records were still arriving. Fix `Import` so it meets the requirements below.

## Requirements
- Every record received is passed to `save`, one at a time, in order; once `records` is closed, `Import` returns the count and nil.
- **An upload that keeps sending is never cut off, however long it runs.**
- `Import` gives up with the count so far and `ErrStalled` once it has been waiting `idle` for the next record (or the first) without one arriving: exactly `idle` after it started waiting, not later.
- Time spent in `save` (the database can be slow) is not waiting: the idle clock starts when `Import` is ready for the next record.
