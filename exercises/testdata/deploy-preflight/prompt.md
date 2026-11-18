## The program
Before a deploy, `preflight` runs four checks at once, and one of them fails.

## Questions
1. What does it print? Explain both lines.
2. Once `preflight` has returned and every check has finished, is anything left behind? If so, say which goroutines, where they are blocked and why.
3. How would you fix `preflight`, and what would the program print then?
