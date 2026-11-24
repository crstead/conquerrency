## The program
A payments service settles card payments with the card network and writes an audit trail entry for each one, which regulators require. When the service is stopped, it has a grace period of 300ms here (seconds in production). SIGTERM arrives 50ms after five payments were started; no settlement takes longer than 100ms.

## Questions
1. What does it print? Explain each line.
2. Why does `Shutdown` run out of time, when every settlement needs at most 100ms? Where are the settlements that are still running, and will they ever finish?
3. What has been lost, as far as the regulator is concerned?
4. How would you fix the shutdown, and what would it print then?
