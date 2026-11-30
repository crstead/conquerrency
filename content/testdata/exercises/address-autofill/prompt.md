## The program
A shop's checkout fills in the customer's address from their postcode. It asks three address-lookup providers at once and uses the first address found. The team also wants to know how fast each provider is, so `autofill` returns every provider's latency for the latency dashboard (`record` stands in for it).

## Questions
1. Run it a few times. What latencies does the dashboard get for each provider, and what can change from run to run?
2. Is anything wrong with `autofill`? If so, which accesses conflict, and why is the winning provider's entry safe when the others aren't?
3. How would you fix it so that the dashboard still gets a latency for every provider, without the customer waiting for the slowest one?
