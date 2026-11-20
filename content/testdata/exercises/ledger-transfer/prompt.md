## The program
A payments service keeps account balances in a `Ledger` owned by one goroutine. A transfer checks that the sender has enough money before moving it.

## Questions
1. What happens when you run it? Say where each goroutine is at that moment.
2. Would making the request channel buffered (`make(chan request, 8)`) fix it? Why or why not?
3. How would you fix the transfer, and what does the program print then?
