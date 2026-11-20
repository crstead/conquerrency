The starter only has the quiet rule. Its `time.After(quiet)` is made afresh on every pass of the `select`, and every edit is a pass, so it fires only after a gap of `quiet` with no edit. That part is right, but there is no `maxDelay` at all: someone who never pauses for `quiet` is never saved until they close the document, and a crash loses everything.

The two rules need two different kinds of timer:

- The quiet timer measures from the most recent edit, so every edit restarts it.
- The max timer measures from the first unsaved edit, so it starts when the document goes from saved to unsaved and is left alone by later edits.

Make each timer once and control them explicitly:

```go
case d, ok := <-edits:
	...
	if !dirty {
		maxT.Reset(maxDelay) // first unsaved edit: start the max clock
	}
	doc, dirty = d, true
	quietT.Reset(quiet)      // every edit restarts the quiet clock
```

When either fires, save, mark the document clean and stop both. With nothing unsaved, neither timer should be able to fire a save, so their cases are turned off with nil channels (`var quietC, maxC <-chan time.Time`, set to the timers' channels only while dirty). A nil channel is never ready, so the `select` waits only for edits.

The Go 1.23 timer semantics make the resets safe. A timer's channel is unbuffered, and `Reset` and `Stop` guarantee that no value from before the call is received after it. So a max timer that ran out while its case was off, just after a quiet save, can't deliver a stale tick when the next edit re-arms it. Before Go 1.23 each `Reset` needed a `Stop` and drain first, and getting that wrong either delivered stale ticks or blocked.

Tempting fixes that fail:

- A second `case <-time.After(maxDelay):` next to the quiet one. `time.After` in a `select` is a fresh timer on every pass, so every edit pushes it back too: it's a second quiet timer with a longer delay, and continuous typing is still never saved.
- One max timer, but reset on every edit. The same mistake, made with `Reset`: it measures from the last edit, not the first unsaved one.
- A ticker every `maxDelay`. It does save continuous typing, but on a schedule fixed when `Autosave` started rather than `maxDelay` after the first unsaved edit, so a save can come almost straight after an edit, or nearly twice `maxDelay` after it.

## Rubric
1. The starter has no `maxDelay` at all: its `time.After(quiet)` is a fresh timer on each pass, so it only fires after a pause, and someone who keeps typing is never saved.
2. The max clock must start at the first unsaved edit and not be restarted by later edits, while the quiet clock restarts on every edit; a `time.After(maxDelay)` in the `select`, or resetting the max timer on each edit, restarts it and never fires during continuous typing.
3. Use timers made once, `Reset` at the right moments (the quiet one on every edit, the max one only when the document becomes unsaved), and turn their cases off while nothing is unsaved (nil channels), so nothing is saved twice or when clean.
4. Since Go 1.23, `Reset` and `Stop` guarantee no stale value is received afterwards, so re-arming a timer that fired while its case was off needs no drain.
