The timeline, with each request to the provider taking 300ms:

- 0ms: A finds no refresh in flight and starts one (call 1) with `secret-v1`.
- 100ms: `RotateSecret` sets `inflight` to nil, so call 1 is forgotten. A still holds it.
- 150ms: B finds nothing in flight and starts call 2 with `secret-v2`. `inflight` is now call 2.
- 300ms: call 1 returns `token-1` to A, and then runs `s.inflight = nil`. But `inflight` isn't call 1 any more, it's call 2: A's refresh has just forgotten B's.
- 350ms: C finds nothing in flight and starts call 3, while call 2 is still running.
- 450ms: call 2 returns `token-2` to B. 650ms: call 3 returns `token-3` to C.

So it prints `A: token-1`, `B: token-2`, `C: token-3` and `tokens issued: 3`. No two workers share a refresh. A's and B's not sharing is intended (the secret changed in between); C's not joining B is the bug. It's the same every run: the events are far enough apart for the timing not to vary.

The cause is that the end of a call clears whatever is in flight, not itself. That's safe only as long as nothing can replace the entry while the call runs. Once something can (a forget, a rotation, a refresh-now), a finishing call wipes out its successor, and the successor then has no protection: everyone arriving after that starts a refresh of their own. And each of those, when it ends, wipes whatever call came after it, so the duplicates continue for as long as callers keep overlapping.

With this provider that's worse than wasted requests. Issuing `token-3` at 650ms revokes `token-2`, which B got only 200ms earlier: B's next request to the partner API is rejected, B refreshes again, which revokes C's token, and so on. The workers keep revoking each other's tokens, which is a refresh storm against the provider, and each worker's calls to the partner keep failing.

The fix is to clear the entry only if it's still this call:

```go
s.mu.Lock()
if s.inflight == c {
	s.inflight = nil
}
s.mu.Unlock()
```

(With a map of calls by key, the same check is `if g.calls[key] == c { delete(g.calls, key) }`. `golang.org/x/sync/singleflight` does exactly this, because of its `Forget`.) Now at 300ms call 1 sees that `inflight` is call 2 and leaves it alone, C joins call 2 at 350ms, and it prints `A: token-1`, `B: token-2`, `C: token-2` and `tokens issued: 2`: one refresh per secret.

## Answer
It prints `A: token-1`, `B: token-2`, `C: token-3` and `tokens issued: 3`: no two workers share a refresh.

- The rotation at 100ms forgets A's refresh, so B starts a new one at 150ms. When A's refresh ends at 300ms it sets `inflight = nil`, which by then is B's refresh, so C at 350ms finds nothing in flight and starts a third.
- A finishing call clears the entry whatever it holds, rather than only if it's still its own: after a forget, it wipes out the call that replaced it.
- Issuing `token-3` revokes `token-2`, so B's token is dead 200ms after B got it; its next refresh revokes C's, and so on: duplicate refreshes that keep revoking each other's tokens.
- Fix: `if s.inflight == c { s.inflight = nil }`. It then prints `A: token-1`, `B: token-2`, `C: token-2` and `tokens issued: 2`.

## Rubric
1. It prints `A: token-1`, `B: token-2`, `C: token-3`, `tokens issued: 3`: three refreshes, none shared.
2. After the rotation forgot A's refresh, A's refresh, on finishing, cleared `inflight` though it then held B's refresh, so C found nothing in flight and started a duplicate.
3. Each new token revokes the last, so B's token is revoked almost at once; with more workers the duplicates go on, each revoking the others' tokens (a refresh storm).
4. Fix: clear the entry only if it is still this call (`if s.inflight == c`); then C joins B's refresh and it prints `A: token-1`, `B: token-2`, `C: token-2`, `tokens issued: 2`.
