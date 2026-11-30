`forecast` asks the three providers at once and returns the first reply on `replies`, whatever it is. A reply is a forecast or an error, and `forecast` doesn't look at which.

For Chamonix every provider has a forecast. nimbus is the fastest, at 20ms, so the page shows its forecast.

For Zermatt, nimbus has no coverage for Switzerland, and like most failures it says so quickly: its error comes back at 5ms, long before stratus's forecast at 60ms. That error is the first reply, so it's what the page shows:

```
Chamonix: -4°C, fresh snow (nimbus)
Zermatt: forecast unavailable: nimbus: no coverage for this country
```

And returning cancels `ctx`, so stratus and cirrus, which would have answered, are called off. The fastest reply isn't the most useful one: errors are usually faster than answers (a refused connection, a 404, a rejected API key), so taking the first reply favours them. The more providers you ask, the more likely it is that one of them fails fast and decides the answer.

The race should be for the first *success*. Keep receiving, skip the errors, and give up only when every provider has failed:

```go
var errs []error
for range providers {
	r := <-replies
	if r.err == nil {
		return r.text, nil
	}
	errs = append(errs, r.err)
}
return "", errors.Join(errs...)
```

Zermatt then shows stratus's forecast, `-4°C, fresh snow (stratus)`, at 60ms; Chamonix still shows nimbus's at 20ms. When every provider fails, it returns all their errors joined, so the page (and the logs) say why each one failed rather than just the first to fail.

Nothing is left behind, either way: `replies` has room for every provider's reply, so the providers that are cancelled or lose can still send theirs and finish after `forecast` has returned.

## Answer
It prints `Chamonix: -4°C, fresh snow (nimbus)` and `Zermatt: forecast unavailable: nimbus: no coverage for this country`.

- `forecast` returns the first reply, and a reply can be an error. For Zermatt, nimbus's "no coverage" error arrives at 5ms, before stratus's forecast at 60ms, so the error is what's shown.
- Returning cancels the context, so stratus and cirrus, which had forecasts, are called off.
- Fix: keep receiving until there's a reply without an error, collecting the errors; return them all (e.g. `errors.Join`) only once every provider has failed. Zermatt then shows `-4°C, fresh snow (stratus)`.

## Rubric
1. It prints Chamonix with nimbus's forecast and `Zermatt: forecast unavailable: nimbus: no coverage for this country`.
2. `forecast` returns the first reply whether it's a forecast or an error; nimbus's error comes back first (5ms, before stratus's 60ms), and returning cancels the others, which would have had a forecast.
3. Fix: skip errors and return the first successful reply (Zermatt then shows stratus's forecast), and when every provider has failed, return an error that includes all of their errors.
