## The program
An insurer's website prices motor insurance quotes in the background while it builds the quote page: `StartQuote` asks the rating engine for a price, and `Result` waits for it. `run` builds the quote pages for a new driver and for a returning customer.

## Questions
1. What happens when you run it? Say what it prints, and where each goroutine is at the end and why.
2. The team's tests stub the rating engine with one that takes a second, and they all pass. Why do they pass, and what is different about the second quote here? Would calling `Signal` instead of `Broadcast`, or broadcasting before unlocking, change anything?
3. Fix `Quote` so that `Result` returns the price whenever it's called, as often as it's called, from any number of goroutines. Explain why your fix works.
