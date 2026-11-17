Read `main.go` in your workspace.

1. What does it print? Explain how `mergeAll` comes to return.
2. Is anything wrong with this program beyond what it prints? Be specific about any goroutine involved.
3. Fix `mergeAll` so it returns once both channels are closed. A colleague suggests replacing the counter with two flags, `aOpen` and `bOpen`, looping `for aOpen || bOpen`. Would that be a good fix?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
