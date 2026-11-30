The first two cars take both spaces and `run` prints `full: 2 of 2 spaces taken`. The next three cars each find `free == 0` and call `p.cond.Wait()`, which releases the lock and parks them.

When `LK21 FMX` leaves, `free` goes to 1 and `Broadcast` wakes all three. One at a time, each gets the lock back and returns from `Wait`. But `Enter` checked `free` only once, with an `if`, before waiting. None of them checks again, so all three run `p.free--`: `free` goes from 1 to 0, -1, -2. The program prints `after one car left: 4 cars inside`, two more than there are spaces.

Returning from `Wait` means only that someone called `Signal` or `Broadcast`. It doesn't mean the condition holds. Another goroutine may have changed it again between the wake-up and the moment this one gets the lock back. So the check goes in a loop around `Wait`, and is made again, with the lock held, after every wake-up:

```go
for p.free == 0 {
	p.cond.Wait()
}
p.free--
```

With the loop, the first car to get the lock takes the space. The other two find `free == 0` and wait again for the next car to leave. The program then prints `after one car left: 2 cars inside`.

`Signal` instead of `Broadcast` wouldn't make the `if` safe. It wakes one car, but between `Leave` unlocking and the woken car getting the lock back, a car that has just reached the barrier can take the lock, see `free == 1` and drive straight in without waiting. The woken car then decrements `free` to -1 all the same. Only rechecking makes the woken car notice that its space has gone. (With the loop, `Signal` would be fine here, since one free space is work for one car; `Broadcast` just costs a few extra wake-ups.)

## Answer
It prints `full: 2 of 2 spaces taken` and then `after one car left: 4 cars inside`.

- The three queued cars all wait in `Enter`. When one car leaves, `Broadcast` wakes all three, and since `Enter` checks `free == 0` with an `if`, none of them checks again after waking: each decrements `free` (to -2), so four cars are in a two-space car park.
- `Signal` wouldn't fix it: a car arriving between the `Leave` and the woken car getting the lock back can take the space without waiting, and the woken car still goes in, since it doesn't recheck.
- Fix: wait in a `for p.free == 0 { p.cond.Wait() }` loop, so a woken car checks again under the lock and waits again if the space has gone.

## Rubric
1. It prints `full: 2 of 2 spaces taken` and then `after one car left: 4 cars inside`: `Broadcast` wakes all three queued cars and each takes a space, though only one was freed.
2. `Enter` checks the condition with an `if`, so a woken car doesn't check again: returning from `Wait` doesn't mean the condition holds, since others can change it before the woken goroutine gets the lock back.
3. `Signal` isn't a fix: a newly arriving car can take the freed space before the woken car gets the lock, and the woken car still goes in.
4. Fix: `Wait` in a `for` loop that rechecks `free == 0` under the lock after every wake-up.
