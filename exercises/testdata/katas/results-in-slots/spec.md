Write `Map(in, f)`: it calls `f` on every element of `in`, each call in its own goroutine, all at the same time, and returns the results in input order, so `out[i] == f(in[i])`.

- Allocate the result slice up front and let each goroutine write only its own element. No mutex and no channels: goroutines writing to different elements of a slice don't race.
- Return only once every call has finished. `in` may be empty; then return an empty slice.
