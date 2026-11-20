## The program
A trading app fans stock quotes out to subscribers through a `Feed`. A price alert subscribes, waits for its stock to reach a limit, sends the user a notification and unsubscribes. `run` sets up one alert and publishes five quotes.

## Questions
1. What happens when you run it? Say what it prints, and where each goroutine is at the end and why.
2. Does it happen on every run? Would giving each subscriber channel a buffer fix it, given that the real feed never stops publishing?
3. How would you fix it so an alert can safely unsubscribe as soon as it has fired? Watch out for what else could then go wrong.
