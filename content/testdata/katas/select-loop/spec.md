Write `Serve(nums, words, quit)`: one loop that handles two inputs and a quit signal.

- Loop around a single `select` with three cases: a number from `nums` (add it to the sum), a word from `words` (append it to the list), and `quit`.
- Wait on all three at once, so whichever input has a value is handled first, in any order and any mix. No `default` case: between values the loop blocks rather than spins.
- When `quit` is closed, return the sum and the words received so far (in arrival order; nil if none), straight away, even if no input ever had a value.
- In this Drill `nums` and `words` are never closed.
