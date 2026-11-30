Write `Run(jobs, n, work)`: it starts `n` worker goroutines (`n` is at least 1), numbered `0` to `n-1`, that all receive from the one `jobs` channel. Worker `w` calls `work(w, job)` for each job it receives, one job at a time.

- Every job sent on `jobs` is handled exactly once, by whichever worker is free.
- `Run` returns once `jobs` has been closed and every job has been handled.
- With 10 one-second jobs and 3 workers, `Run` takes 4 seconds.
