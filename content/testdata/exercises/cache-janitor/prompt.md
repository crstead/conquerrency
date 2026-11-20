## The program
A `Cache` expires its entries with a janitor goroutine driven by a `time.Ticker`. `run` uses one cache for a while, then builds and closes 100 short-lived ones, as the admin API does for each report.

## Questions
1. What does it print? Explain each line.
2. What happens to a cache's janitor goroutine when `Close` is called? Be specific about where it is and why.
3. How would you fix `Close`, and what would the last line print then?
