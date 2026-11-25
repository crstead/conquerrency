Without `-race` the program usually prints sensible counts: a few house ads, then ads from rules v1, then from v2. With `-race` it reports a data race between the second `Load`'s plain writes to `ads` (or `version`) and `AdFor`'s plain reads of them on the ad servers.

**Why the first `Load` is safe.** An atomic store and an atomic load that sees it create a *happens-before* edge: everything the loader wrote before `t.loaded.Store(true)` is visible to a goroutine whose `t.loaded.Load()` returns `true`. Before the first `Store`, every server sees `false` and doesn't touch the fields. After it, a server only reads them after a load that saw `true`, so the reads are ordered after the writes. This is the publication pattern, and it's correct.

**Why the second isn't.** The flag only orders the writes made *before the store that the load saw*. Once it's `true` it stays `true`, so a server that checked it a moment ago, against the first store, reads `ads` with nothing ordering that read against the second `Load`'s writes, which happen while the servers keep reading. That's a data race on `ads` and `version`. It also means the pair isn't consistent: a server can read the new `version` with the old `ads`, or the other way round, and report the wrong rules version for an ad. The servers never write anything the loader reads, so no edge can run from their reads to its writes.

**The colleague's fix doesn't work.** A server that loaded `true` just before `Store(false)` is still on its way to reading `ads` while the fields are being written, and nothing orders the two. The reads that came before the reload aren't ordered with its writes either. It's still a data race, and for a while every visitor sees the house ad.

**The fix** is to publish a new value every time instead of writing to a published one. Put the rules in one struct that is never changed once stored, and keep an `atomic.Pointer` to it:

```go
type Rules struct {
	Version int
	Ads     map[string]string
}

type Targeting struct{ rules atomic.Pointer[Rules] }

func (t *Targeting) Load(version int, ads map[string]string) {
	t.rules.Store(&Rules{Version: version, Ads: maps.Clone(ads)})
}

func (t *Targeting) AdFor(segment string) (string, int) {
	r := t.rules.Load()
	if r == nil {
		return "house ad", 0
	}
	return r.Ads[segment], r.Version
}
```

Every `Store` publishes a value whose fields were all written before it, and every reader gets a version and ads that belong together. A `sync.RWMutex` around the fields would also be correct, at the cost of the servers taking a lock on every request.

## Answer
1. A data race between `Load`'s plain writes to `ads`/`version` in the second load and `AdFor`'s plain reads of them on the ad servers.
2. The first `Load` writes the fields and then stores `true`; a server that loads `true` is ordered after those writes (happens-before), and before that it doesn't read them. After that the flag stays `true`, so it orders nothing about later writes: the second `Load`'s writes are unordered with the servers' reads.
3. No. A server that saw `true` before the `Store(false)` can still be reading while the fields are written, and earlier reads still aren't ordered with the writes; it's still a race (and the house ad shows meanwhile).
4. Never write to published fields: build a new immutable struct holding version and ads, and publish it with an `atomic.Pointer` `Store`; `AdFor` loads the pointer once (nil means the house ad). Or guard the fields with a `sync.RWMutex`.

## Rubric
1. `-race` reports a data race between the second `Load`'s plain writes to `ads`/`version` and `AdFor`'s reads of them.
2. The first load is safe because the fields are written before `loaded.Store(true)`, and a load that sees `true` happens after that store; once the flag is `true` it orders nothing about later writes, so the reload's writes race with the servers' reads.
3. Clearing and setting the flag around the writes doesn't help: a server that already saw `true` can still be reading during the writes.
4. Fix: publish a new, never-changed struct holding the version and the ads through an `atomic.Pointer` (or use a `sync.RWMutex`).
