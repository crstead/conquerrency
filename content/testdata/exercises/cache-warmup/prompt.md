## The program
A service fills three caches at the same time before it starts taking traffic. Today the user database is down.

## Questions
1. What does it print? Two of the warmers fail: why is this error the one reported, and what happens to the other errors?
2. The user warmer fails after 50ms. Why does `warm` take as long as it does, and what does each of the other two warmers do once it has failed?
3. How would you change the warmers so that startup is called off within about 50ms of the failure?
