## The program
A hotel booking site computes local taxes on each booking with a tax service, through a circuit breaker. Each booking gives up after 50ms. The tax service's SDK takes no context, so the breaker's `Call` enforces the deadline itself. In `run`, the tax service goes down, then comes back up, cold.

## Questions
1. What does it print? What state is the breaker in at the end, and will it ever leave it?
2. Suppose instead that the tax service hangs, so that every booking times out, and never comes back with an error. What does the breaker do?
3. One colleague suggests recording `f`'s result from its goroutine whenever `f` returns, even after the booking has given up. Another suggests recording the timeout as a failure when the booking gives up. What would each do to the breaker? Which would you choose, and what does it have to be careful about?
