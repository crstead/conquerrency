## The program
A checkout form accepts a pasted list of coupon codes and applies the first one that still works. It runs on a long-lived server.

## Questions
1. What does it print? Explain the second number.
2. Where exactly is each goroutine that is left over, and will any of them ever finish?
3. How would you fix `firstValid` so that it still returns as soon as it has a valid code but leaves nothing behind, and what does the program then print?
