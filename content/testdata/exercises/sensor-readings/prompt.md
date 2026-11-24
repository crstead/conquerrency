A cold-storage warehouse logs the temperature in every freezer for food-safety audits. A gateway reads all the freezers' sensors during a shift and `Run` writes their readings to a time-series database in batches, since the database charges per write. At the end of the shift every sensor closes its channel.

## Your task
The auditors have found a gap at the end of every shift: the last readings before the shift ended are never in the database. Fix `Run` so it meets the requirements below.

## Requirements
- Every reading from every sensor is written exactly once, in batches of at most `size`.
- A batch is written as soon as it has `size` readings, or `maxWait` after its first reading arrived if it isn't full by then.
- **Once every sensor has closed its channel, `Run` writes the readings it still has straight away, and returns.**
- `write` is never called with an empty batch, and never by two goroutines at once.
