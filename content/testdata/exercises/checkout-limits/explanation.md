The rule file has a blank line. When `load` reaches it, `strings.Fields` returns no fields, and `f[1]` panics with `index out of range [1] with length 0`. By then `load` has already put `GB` and `FR` into `r.limits`, and `DE` and `NG` never get there.

What `sync.Once` does with a panic is the heart of it. Its documentation says that if `f` panics, `Do` considers it to have returned, and future calls of `Do` return without calling `f`. Of the three first checkouts, one runs `load` and panics. `handle` recovers it, so that request fails with an internal error. The other two were waiting in `Do`, or arrive after it. They return from `Do` without running anything and read the half-built map. Nigeria isn't in it, so their orders of 900 are allowed. From then on the rules are permanently partial: GB and FR are enforced, and every country after the blank line is unlimited. It prints:

```
first checkouts: 1 failed, 2 allowed
GB 6000 allowed: false
FR 3500 allowed: true
DE 9000 allowed: true
NG 900 allowed: true
rule file fetches: 1
```

There's no data race: the writes in `load` happen before `Do` returns in every caller, panic or not. The failure is silent. One request logged an error, and the service then quietly ran without half its limits. That's "fail open" on a risk check.

`sync.OnceValue(func() map[string]int { … })` treats a panic differently: it remembers the panic and re-panics with the same value on *every* call. With `handle` recovering, every checkout would fail with the same internal error (3 of the first 3, and all four later ones), still with one fetch. Because the map is only handed out when the function returns normally, no caller can ever see a half-built one. That fails closed and loudly, which is the safer behaviour for a risk check: someone notices at once and fixes the file. Building the result in a local variable and assigning it only at the end helps for the same reason. It's even better for the parser to return an error for a malformed line instead of panicking (`sync.OnceValues`), which states the failure outright.

## Answer
It prints `first checkouts: 1 failed, 2 allowed`, then GB 6000 `false`, FR 3500 `true`, DE 9000 `true`, NG 900 `true`, then `rule file fetches: 1`.

- The blank line makes `f[1]` panic partway through `load`, after GB and FR are in the map.
- A panic in `once.Do`'s function still counts as done: the one caller that ran it fails (the panic is recovered), and the others, waiting or later, return from `Do` without running it and use the half-built map, so DE and NG have no limit from then on.
- With `sync.OnceValue`, the panic is cached and re-raised on every call, so every checkout fails with the same error and no partial map is ever used. That fails closed, which is safer for a risk check (better still: return an error and use `sync.OnceValues`).

## Rubric
1. It prints 1 failed, 2 allowed for the first checkouts, then GB 6000 refused and FR 3500, DE 9000 and NG 900 allowed, with one fetch of the rule file.
2. The blank line panics partway through `load`; `Once` treats a panicking function as done, so the other callers return from `Do` without running it and every later call uses the half-built map, in which DE and NG have no limit.
3. `sync.OnceValue` re-panics with the same value on every call and never hands out a partial result, so every checkout would fail; failing closed and loudly is safer here than silently running with half the limits.
