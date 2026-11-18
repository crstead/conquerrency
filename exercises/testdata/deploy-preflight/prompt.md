Read `main.go` in your workspace. Before a deploy, `preflight` runs four checks at once, and one of them fails.

1. What does it print? Explain both lines.
2. Once `preflight` has returned and every check has finished, is anything left behind? If so, say which goroutines, where they are blocked and why.
3. How would you fix `preflight`, and what would the program print then?

Answer in your own words in the chat. Once you've answered, `/run` shows what it really does.
