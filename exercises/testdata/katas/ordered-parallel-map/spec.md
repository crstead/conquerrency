Write `Map(in, workers, f)`: it calls `f` on every element of `in` using `workers` goroutines (at least 1), and returns the results in input order, so `out[i] == f(in[i])`, however the calls finish.

- At most `workers` calls of `f` run at once, and that many whenever there are elements waiting: 10 one-second calls on 3 workers take 4 seconds.
- `f` is called exactly once per element. Return only once every call has finished.
- `in` may be empty; then return an empty, non-nil slice.
