## The program
A job scheduler runs nightly jobs with `runJob`, which uses `time.AfterFunc` to page the on-call engineer when a job overruns its deadline. `run` runs a quick backup and a slow reindex.

## Questions
1. What does it print? Is that what the author meant?
2. When `t.Stop()` returns false, what does that tell `runJob`, and what doesn't it? Is the way `runJob` and the callback share `status` correct?
3. Fix `runJob` so it reliably reports `timed out` for a job that overran (and still pages), and explain why your version is correct.
