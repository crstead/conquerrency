## The program
An online shop shows "you might also like" recommendations on its product pages, from a model server. A circuit breaker stops page views from waiting on the model server while it's down. To avoid locking, the breaker's state is owned by one goroutine, and callers talk to it over channels. In `run`, the model server goes down, restarts, and then a burst of page views comes in.

## Questions
1. What does it print? The breaker is meant to let a single trial call through after the cool-down: why doesn't it?
2. There's no mutex, only one goroutine touches the state, and `-race` reports nothing. How can callers still race with each other here?
3. Fix it, keeping the owner goroutine, and explain why your fix lets exactly one call through.
