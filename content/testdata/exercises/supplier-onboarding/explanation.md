`Lookup` borrows the shape of "first error cancels the rest" for a race to the first answer. An `errgroup` with a context cancels it on the first error any function returns, so `Lookup` makes success an error, `errFound`, to have the group call off the other mirrors when one answers. That works when the first thing to happen is an answer. But a real failure is an error too, and the group can't tell the two apart: whichever comes first cancels the context.

Mirrors that are "briefly unavailable" fail fast: a `503` or a refused connection comes back in a millisecond or two, long before a healthy mirror finds the record. So the failing mirror's error cancels the context, the healthy mirrors give up with `context canceled`, and `g.Wait` returns the first error. `Lookup` reports the company as unchecked though another mirror was about to answer. The more mirrors there are, the more likely it is that one of them fails first: adding mirrors for reliability made lookups fail more often.

When every mirror fails, it goes wrong in a second way: `g.Wait` keeps only the first error, and every other mirror's reason is thrown away.

The two patterns want opposite things. In an errgroup, any one failure dooms the whole job, so the first error is the answer and the rest are pointless. In a race between equivalent sources, any one success is the whole answer, and a failure only means "wait for the others". So the context must be cancelled by the first *success*, or once every source has failed, never by a failure. That's easiest without an errgroup: a context cancelled when `Lookup` returns, and a channel with room for every mirror's result:

```go
results := make(chan result, len(mirrors))
...
var errs []error
for range mirrors {
	r := <-results
	if r.err == nil {
		return r.c, nil
	}
	errs = append(errs, r.err)
}
return Company{}, fmt.Errorf("company %s: %w", number, errors.Join(errs...))
```

The deferred `cancel()` calls off the mirrors still working once there's an answer. The buffer lets those losers send their `context canceled` results and finish, though nobody receives them. And when the caller's `ctx` is done, every mirror gives up with an error wrapping `ctx.Err()`, so `Lookup` returns at once with all of them.

Tempting fixes that fail:

- Keeping the errgroup but returning `nil` on a failure, so it can't cancel anything. Then when every mirror fails, `g.Wait` returns `nil` and `Lookup` has no error to report, not even the caller's `ctx.Err()`.
- A plain `errgroup.Group` with a `sync.Once` that saves the first record and cancels. Failures no longer call anything off, but `Wait` still returns only the first error, so when every mirror fails the others' reasons are lost.
- A results channel without a buffer: the mirrors that lose block for ever sending their results once `Lookup` has returned.

## Rubric
1. In the errgroup, any error cancels the context, including a real failure; a mirror that fails fast (a `503`) calls off the healthy mirrors, which return `context canceled`, and `Lookup` fails though another mirror would have answered.
2. A race to the first answer is cancelled by the first success (or when every source has failed), never by a failure: a failure only means waiting for the others; that's the opposite of first-error-cancels-the-rest.
3. The fix: a context cancelled when `Lookup` returns, results on a channel with room for every mirror, the first success returned, and the errors collected and all returned (e.g. `errors.Join`) only once every mirror has failed.
4. Swallowing failures in the group loses the error when all fail, a plain group's `Wait` keeps only the first error, and an unbuffered channel leaves the losers blocked on their sends.
