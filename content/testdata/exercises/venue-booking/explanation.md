`holdAll` was written to avoid a deadlock: if a room is held by someone else, it gives back what it has rather than wait while holding it. That part works; no booking waits on another for ever. But two bookings can still keep each other from finishing, by both being polite at the same moments. With the gala listing `hall, garden` and the wedding `garden, hall`, started together:

- 0–1ms: the gala holds the hall, the wedding the garden.
- 1–2ms: the gala tries the garden and the wedding the hall. Both are held, so both fail.
- 2–3ms: both release the room they got.
- then both wait the same 5ms, and start again at the same moment, in the same state as at 0ms.

Every round repeats the last one, until the contexts end and both return `context.DeadlineExceeded`. Both goroutines are busy all along, calling the service and backing off; neither is blocked, but neither makes progress. That is a livelock. Nothing in the timing ever breaks the symmetry: every call takes the same time, and the delay is fixed. In production the timing jitters a little, so it often sorts itself out after a few rounds, and sometimes doesn't, which is the "sometimes" in the report. A ring of three bookings, each sharing one room with each of the others, does the same.

The fix that removes it is the one that removes deadlocks: take the rooms in one order for everyone, here sorted by name. Two bookings that want the same rooms then go for the same room first. One gets it; the other fails holding nothing and backs off, so the first can go on to hold the rest. Whoever holds the alphabetically last of the held rooms can always go on, so some booking always makes progress, and the others then either get their rooms or find one booked.

Random jitter in the delay would also break the symmetry, and with it these tests pass too: the bookings stop retrying in step and one soon gets through. But it only makes a repeat unlikely, not impossible, and every collision still costs a round. A consistent order makes a second collision impossible, with no change to the delay.

Tempting fixes that fail:

- A longer fixed delay. Both bookings still wait exactly as long as each other, so they meet again in the same state, only less often.
- Retrying at once, with no delay. Each call to the service takes the same time, so the two still keep in step.
- Keeping the rooms already held and retrying only the one that failed. Now each booking holds one room and waits for the other's: in effect the deadlock the release was meant to avoid, broken only when the contexts end.

## Rubric
1. Two bookings that list the same rooms in opposite orders each hold their first room, fail on the other's, release, wait the same fixed delay and start again in step, so each round repeats the last for ever: a livelock, where both goroutines keep working but neither makes progress, until the contexts end.
2. The fixed delay and equal call times keep the two in step; a longer fixed delay, or no delay at all, leaves them in step, and keeping the held rooms while retrying turns it into each waiting for the other's room.
3. The fix is to hold the rooms in one order for every booking (sorted by name), so bookings that conflict go for the same room first and the loser backs off holding nothing; random jitter on the delay only makes repeated collisions unlikely.
