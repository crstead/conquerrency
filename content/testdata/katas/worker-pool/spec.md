Write `Pool(jobs, workers, f)`: it starts `workers` goroutines (at least 1) that receive from `jobs` and send `f(job)` for each one on a results channel, and returns that channel at once.

- At most `workers` calls of `f` run at once, and that many whenever there are jobs waiting: 10 one-second jobs on 3 workers take 4 seconds.
- Each result is sent as soon as it's ready, in whatever order the jobs finish, not held back until the end.
- The results channel is closed once `jobs` has been closed and every result has been sent.
- The caller receives every result until the channel is closed.
