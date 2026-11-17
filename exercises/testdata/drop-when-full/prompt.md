Read `main.go` in your workspace.

1. What does it print? Explain what `Log` and `Flush` do with each line.
2. What would it print if `NewLogger` made the channel unbuffered (`make(chan string)`), and why?
3. `Next` is meant to wait until a line has been recorded. It returns the right line, so what is wrong with it, and how should it be written?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
