## The program
A dental clinic sends appointment reminders by SMS. The provider's API is behind a circuit breaker, so that when the provider is down the clinic's system stops hammering it for a minute. `run` sends one long reminder, and while it's still being sent the provider goes down and three more reminders fail.

## Questions
1. What does it print? Explain the second line: what state is the breaker in, and why, given that the provider is still down?
2. What happens to the next reminders the clinic sends?
3. `go run -race` reports nothing. Is there a race here at all? If so, what kind?
4. How would you fix `Call`?
