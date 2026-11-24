## The program
A retailer's nightly job posts each store's loyalty points to the points ledger. It runs in a container, and a deploy stops it with SIGTERM; the job is supposed to finish the stores it has started before it exits. Here the signal arrives while three stores are being posted.

## Questions
1. What does it print? Explain each line.
2. The program does wait for the posts in progress (`wg.Wait()`). Why does that not give a graceful shutdown here?
3. How would you change it so the posts in progress are finished on SIGTERM, while a post that hangs still can't keep the container from stopping? What would it print then?
