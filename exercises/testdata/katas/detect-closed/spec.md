Write `Take(ch, n)`: it receives up to `n` values from `ch`, in order, and returns them with `true` if it got all `n`; if `ch` is closed before then, it returns the values it got (possibly none) with `false`.

- Detect the close with the two-value receive `v, ok := <-ch`, not with `for … range`: this is the form you need wherever `range` doesn't fit, such as a single receive or a `select` case.
- A zero value is an ordinary value, not the end: `ch` may carry `0` or `""`.
- Never receive more than `n` values; with `n` = 0, don't receive at all and return no values with `true`. Block while `ch` is open but empty.
