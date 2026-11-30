## The program
A wholesaler's billing system prices every invoice line at the customer's contract price. `PriceClient` reads prices from two replicas of the pricing database, hedging slow reads. The same `PriceClient` serves the price API, where each call gets the HTTP request's context, and the nightly invoicing job, which runs with `context.Background()` and prices millions of lines. `run` prices one invoice as the job does.

## Questions
1. What does it print? Explain the last number.
2. Which goroutines are left over? Say where each one is blocked, and why `cancel()` doesn't free it.
3. In the price API, does `Price` leave anything behind? Why is it different there?
4. How would you fix `Price`?
