## The program
An editor hands documents to a background spell-checker, then the user closes the editor while a check is still on its way back.

## Questions
1. What does it print? Explain both lines.
2. The comment on `checker` says cancelling `ctx` shuts it down. Does it, here? If anything is left behind, say which goroutine, where it is blocked and why.
3. How would you change `checker` so that cancelling always stops it, and what would the program print then?
