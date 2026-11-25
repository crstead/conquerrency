It prints:

```
tick 1: A sidestep, B sidestep; A at 0 in lane 1, B at 1 in lane 1
tick 2: A sidestep, B sidestep; A at 0 in lane 0, B at 1 in lane 0
tick 3: A sidestep, B sidestep; A at 0 in lane 1, B at 1 in lane 1
tick 4: A sidestep, B sidestep; A at 0 in lane 0, B at 1 in lane 0
tick 5: A sidestep, B sidestep; A at 0 in lane 1, B at 1 in lane 1
tick 6: A sidestep, B sidestep; A at 0 in lane 0, B at 1 in lane 0
still face to face after 6 ticks
```

At tick 1 each robot sees the other right in front of it, in its lane, so `polite` steps into the other lane to let it by. Both decide from the same picture of the aisle, before either has moved, so both sidestep, into lane 1, and are face to face again. At tick 2 the picture is the mirror image of tick 1, and they both step back. Every two ticks they are back where they started, so more ticks change nothing: the same two states repeat for ever.

This is a livelock, not a deadlock. Nothing is blocked: the controller sends views and receives moves every tick, and each robot's goroutine gets a view, decides and answers every tick. They are all busy all the time, the robots even move, but they make no progress. The runtime can't detect it, since there is always a goroutine that can run. The cause is symmetry: two parties running the same reasonable rule, reacting to each other at the same moments, each undo what the other's politeness achieved.

To fix it, break the symmetry so only one of them gives way:

- With a fixed rule that both robots apply the same way, such as "if blocked, the robot whose name sorts later sidesteps and the other waits", exactly one moves aside at tick 1 and they pass at tick 2, every time. Any total order works (names, IDs, heading).
- Randomness works too: a blocked robot sidesteps with probability 1/2, otherwise waits. Each tick has a one-in-two chance that exactly one of them moves aside, so they usually pass within a few ticks, but there is no bound; on an unlucky run it takes longer. This is jitter, the same idea as random back-off in retry loops.

So randomness isn't required; a deterministic tie-break is better when the parties can see something that tells them apart.

## Answer
It prints 6 `tick` lines in which both robots sidestep, alternating between both in lane 1 and both in lane 0, never moving along the aisle, then `still face to face after 6 ticks`.

- Each robot sees the other right in front of it in its lane and sidesteps; both decide from the same picture at the same moment, so both switch lanes and are face to face again. Every two ticks they're back at the start, so more ticks would never help.
- None of the goroutines is blocked: the controller sends views and collects moves each tick, and both robot goroutines decide and answer each tick. All busy, no progress: a livelock, which the runtime can't detect, not a deadlock.
- Fix: break the symmetry so only one gives way, e.g. when blocked the robot whose name (or ID) sorts later sidesteps and the other waits; they then pass in 2 ticks every time. A random choice (sidestep with probability 1/2, else wait) also works but only with some probability per tick, with no bound on how long; randomness isn't required.

## Rubric
1. It prints six ticks of both robots sidestepping, both ending up in the same lane each time, then "still face to face after 6 ticks"; the two states repeat every two ticks, so more ticks never help.
2. Both run the same rule on the same simultaneous view, so each gives way at the same moment and they mirror each other: symmetry is the cause.
3. It's a livelock, not a deadlock: no goroutine is blocked; the controller and both robots keep working every tick but make no progress, and the runtime can't detect it.
4. Fix by breaking the symmetry: a deterministic tie-break (only the robot with the later name or ID gives way, the other waits) always resolves it; random giving way also works, but only probabilistically.
