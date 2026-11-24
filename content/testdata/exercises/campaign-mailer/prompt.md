## The program
A marketing platform hands a newsletter campaign to a `Mailer`, which sends the emails with two workers. Right after the campaign has been handed over, the process is redeployed and calls `Shutdown`. Every email `Enqueue` accepted is meant to be sent before the process exits.

## Questions
1. What does it print? Can it change from run to run, and what are the possible values?
2. `Shutdown` waits for the workers. Which emails are lost, and why?
3. How would you fix `Mailer` so that every accepted email is sent before `Shutdown` returns, and `Enqueue` still returns `ErrClosed` afterwards? What does it print then?
