## The program
A company's billing system exports each day's journal entries to the general ledger. Formatting an entry for the ledger's import file is slow, so `postAll` formats them in parallel, and a `Sequencer` makes the workers post them in their original order, as the ledger requires. Entries that don't balance are rejected and reported. `run` exports five entries.

## Questions
1. What happens when you run it? Say what it prints, and where each goroutine is at the end and why.
2. A reviewer points out that the `Broadcast` in `InTurn` wakes every waiting worker each time the turn moves on, though only one of them can go next, and suggests `Signal` instead. Would that be all right? Why or why not?
3. Fix the export so that a rejected entry doesn't hold up the others, which must still reach the ledger in order. How would you make sure that later changes to the worker, such as a new way for it to fail, can't bring this back?
