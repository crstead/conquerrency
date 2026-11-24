`Publish` sends each alert to each subscriber in turn, with a plain blocking send. The email digest takes 100ms per alert. It takes alert 1 at once, its buffer holds alerts 2 to 5, and from alert 6 on, `Publish` waits at `ch <- a` for the email digest to make room, 100ms per alert. Push is waiting with an empty buffer the whole time, but it only gets each alert after the email digest has accepted it. Alert 20 can go into the email buffer only after the digest has taken alert 15, at 1.5s, so push gets it then. It prints `push: alert 20 reached the phones after 1.5s`, then `push: alerts sent: 20`.

So the engineers' phones go at the pace of the mail server. With one subscriber that has stopped reading altogether (a hung mail server), `Publish` would block for ever and no one would be paged at all. A publisher that waits on its subscribers is only as fast as the slowest one.

A bigger buffer doesn't fix that, it only moves the point where it starts. With room for 100, this burst of 20 goes through at once, but a longer outage, or a digest that has stopped, fills 100 as surely as 4, and from then on push waits for email again. It also hides the problem in testing.

The fix is that `Publish` never waits on a subscriber: a non-blocking send to each one, with a policy for a subscriber whose buffer is full:

```go
for _, ch := range subs {
	select {
	case ch <- a:
	default:
		// full: this subscriber misses a (or: is disconnected)
	}
}
```

The slow subscriber pays for its own slowness: it misses alerts (here the digest would have the first few and miss the rest), or the hub disconnects it, closing its channel so it can resubscribe and catch up from somewhere else. Which policy fits depends on the subscriber, but either way the fast subscribers aren't delayed. If the digest mustn't miss anything, it needs its own queue (a goroutine with an unbounded or disk-backed list) so the slowness stays with it.

## Answer
It prints `push: alert 20 reached the phones after 1.5s` and then `push: alerts sent: 20`.

- `Publish` sends to each subscriber in turn with a blocking send; once the email digest's buffer of 4 is full, each `Publish` waits 100ms for it to make room, and push only gets the alert after that.
- Alert 20 can only be sent once the digest has taken alert 15, at 1.5s; so push gets everything at the email digest's pace, and a digest that stopped reading would stop all paging.
- A buffer of 100 only handles bursts up to 100: a longer outage or a stopped subscriber fills it, and then push waits again.
- Fix: a non-blocking send (`select` with `default`) to each subscriber, so a full subscriber misses the alert (or is disconnected) instead of holding up the rest; the slow subscriber loses alerts, not the others.

## Rubric
1. Push gets alert 20 after 1.5s: `Publish` blocks on the email digest's full buffer for each alert after the fifth, and push only gets each alert after that send.
2. The publisher goes at the speed of its slowest subscriber, and one that stops reading stops delivery to everyone.
3. A bigger buffer only delays the problem: a long enough burst or a stopped subscriber fills any buffer.
4. Fix: `Publish` never blocks on a subscriber (non-blocking send with a policy for a full buffer: drop, or disconnect); the slow subscriber misses alerts or is cut off, and the others aren't delayed.
