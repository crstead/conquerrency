## The program
An accounting app fetches its customers' bank statements every night from a bank's API, which allows at most 5 calls in any second and revokes the app's key if there are more. In `fetchAll`, a scheduler goroutine waits for a rate limiter before queueing each customer, and four workers take customers from the queue and call the bank. Tonight the bank is down for maintenance for the first ten seconds of the run: calls made while it's down hang until it's back.

## Questions
1. What does `run` print? Does the app keep to the bank's limit?
2. The limiter itself lets only 5 customers a second into the queue. Explain where the calls in the busiest second come from.
3. Would making the queue unbuffered fix it? Why or why not?
4. How would you change `fetchAll` so it keeps to the limit whatever the bank does?
