## The program
It prints the six tiles in order, and it has done so on every test run so far.

## Questions
1. Is `streamTiles` correct? What does the race detector make of it, and why?
2. The loop waits a millisecond between looks. Does that make it safe? What could go wrong, in principle, even though the output looks right?
3. Rewrite the waiting so each tile is still shown as soon as it and the tiles before it are ready, without polling and without a race.
