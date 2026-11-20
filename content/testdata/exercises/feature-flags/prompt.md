## The program
A web shop keeps its feature flags in a `Flags`, guarded by a mutex because request handlers read them while an admin changes them. `run` turns on two flags, the second of which requires the first.

## Questions
1. What happens when you run it? Say what it prints, if anything, and where the goroutine is at the end and why.
2. A colleague suggests making `mu` a `sync.RWMutex`, with `Enabled` taking `RLock`, since it only reads. Would that fix it? Why or why not?
3. Fix `Flags` so that `Enable` checks the prerequisites, and explain why your fix works.
