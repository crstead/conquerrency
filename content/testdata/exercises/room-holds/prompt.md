An office's room-booking app holds a booked meeting room until someone checks in on the tablet by the door. If nobody has checked in `NoShowAfter` (10 minutes) after the meeting's start time, the booking is released, the room shows as free and the wait list is told (`onRelease`). The app has a new `Holder` for each office's tablets, so the checks go in a shared helper, `checkHolds`, that each one's test runs inside a `synctest` bubble.

## Your task
People keep losing rooms they checked in to on time, or finding rooms still blocked by no-shows, and the current tests (which wait a few real seconds with a shortened hold) pass every time. Write `checkHolds` so it catches these mistakes.

## Requirements
- `checkHolds` reports, with `t.Errorf` or `t.Fatalf`, any `Holder` from `newHolds` that doesn't do all of these: a booked room is released **exactly `NoShowAfter` after the meeting's start time**: until that instant it isn't `Free`, **from that very instant on it is `Free` and `CheckIn` returns `ErrReleased`**, and `onRelease` is called once for it, at that instant.
- Checking in at any time before then keeps the room: it is never released, and stays not `Free`.
- It passes for the real `Holds` (`TestHolds`), every time.
- It runs inside the bubble `TestHolds` sets up and takes no real time. It leaves nothing scheduled when it returns.
