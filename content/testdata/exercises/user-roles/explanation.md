The three requests call `roles("dana")` at the same time, so they share one directory call: one of them runs `loadRoles`, the other two wait, and all three get back `c.roles`. That's not three copies of the roles. A slice is a header pointing at a backing array, and all three callers now hold headers pointing at the same array.

`profilePage` then sorts its slice in place. `slices.Sort` writes to that array, swapping elements, while the two `canRefund` calls read it in `slices.Contains`. Nothing orders the sort's writes with the checks' reads: each goroutine's accesses come after `done` was closed, but not before or after each other's. So it's a data race, and the race detector reports `slices.Sort`'s writes (from `profilePage`) against the reads in `slices.Contains` (from `canRefund`), whichever happens to run first. It's reported whatever the timing, because the race detector looks for missing synchronisation, not for an unlucky interleaving.

One after another, it would be fine. Each request's lookup would find no call in flight, run `loadRoles` itself and get a fresh slice. The sharing only happens when calls overlap, which is why it stays hidden in testing and appears under load.

What a check could get wrong: a swap writes two elements one after the other, so for a moment one role appears twice and the other not at all. A `Contains("refunds")` that reads the array in that moment can miss `refunds` and deny a refund dana is allowed to make, or, in other code, see a role in a place it doesn't belong. Even when the timing is harmless, a race makes the program's behaviour undefined as far as the memory model is concerned.

The cause is that a single-flight group shares its result, and a result that refers to memory (a slice, map or pointer) is then shared by every caller, though each of them thinks it has its own. Two ways out:

- Treat the shared result as read-only: `profilePage` sorts a copy, `slices.Sorted(slices.Values(r))` or `slices.Clone(r)` then sort. That fixes this handler, but the next handler that modifies its roles brings the race back.
- Give each caller its own copy where the sharing happens, so no handler needs to know about it:

```go
func roles(user string) ([]string, error) {
	r, err := lookups.do(user, func() ([]string, error) { return loadRoles(user) })
	return slices.Clone(r), err
}
```

The second is the robust one: the shared result never leaves the group's wrapper, and callers can do what they like with what they get. The copy is cheap next to a directory call. (Returning an immutable type is the other robust option: a string, or a type with only read methods.)

## Answer
Yes, there's a data race. The race detector reports `slices.Sort`'s writes in `profilePage` against `slices.Contains`'s reads in `canRefund`.

- The overlapping lookups share one call, so all three get the same slice: headers pointing at the same backing array. Sorting in place writes to it while the other two read it, with nothing ordering them.
- One after another, each lookup would run `loadRoles` and get a fresh slice, so nothing would be shared; it only shows when requests overlap.
- A check reading mid-swap can miss `refunds` (one role briefly appears twice and another not at all) and deny a refund that's allowed.
- Fix: `roles` returns `slices.Clone` of the shared result, so every caller gets its own copy; sorting a copy in `profilePage` also works, but only until the next handler modifies its slice.

## Rubric
1. It's a data race: `profilePage`'s in-place sort writes the slice while the `canRefund` checks read it.
2. The overlapping lookups share one call and so one slice (one backing array); one after another, each would get a fresh slice from `loadRoles`, so the problem only appears when requests overlap.
3. A refund check can read the array mid-sort and miss `refunds` (or see wrong data), wrongly denying a refund.
4. Fix: give each caller its own copy of the shared result (`slices.Clone` in `roles`, where the sharing happens), rather than relying on every handler to treat it as read-only.
