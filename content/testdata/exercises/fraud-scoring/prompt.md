A card payments service asks a fraud-scoring service for a risk score on every payment. A `Scorer` puts a circuit breaker in front of it; when the breaker refuses, the payment goes through simpler fallback rules instead. During an incident, operators can force the breaker open from the admin console, and reset it when it's over.

## Your task
The example test fails: during an incident an operator forced the breaker open, and seconds later the console showed it closed again, though nobody had reset it. Fix `Scorer` so it meets the requirements below.

## Requirements
- `Score`, `ForceOpen`, `Reset` and `State` are called from many goroutines at once. Scores run at the same time, and a slow score never holds up a refusal or the admin console.
- After 5 failed scores in a row the breaker opens and refuses every score with `ErrOpen` for a minute; then exactly one score goes through as a trial. If it succeeds the breaker closes with its count at 0; if it fails, it opens for another minute from then.
- **`ForceOpen` makes the breaker refuse every score until `Reset`, whatever the service does. `Reset` closes it, with its count at 0.**
- A score that was already in flight when the breaker opened, was forced open or was reset changes nothing when it ends.
