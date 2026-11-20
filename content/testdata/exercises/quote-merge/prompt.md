## The program
A ticker widget merges two exchanges' price feeds and shows the first three quotes. New York has sent its closing quotes; Tokyo is shut for the night, so its feed stays open but sends nothing.

## Questions
1. What does it print? Explain the goroutine count.
2. After the cancel, which goroutines stop and which don't? For each one still there, say where it is blocked and why the cancel doesn't reach it.
3. Suppose the widget didn't `break`, but kept ranging over the merged channel after cancelling, expecting it to be closed. What would happen?
4. How would you fix `merge`?
