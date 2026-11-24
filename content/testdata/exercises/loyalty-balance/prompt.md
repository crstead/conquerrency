## The program
A shop's checkout page has four widgets that each show the member's loyalty points, and they load at the same time. Their lookups go through `group`, so lookups for the same member share one request to the loyalty backend. This morning the backend's first request times out.

## Questions
1. What does it print?
2. How many requests reach the loyalty backend, and why that many? Which widget's lookup makes each request?
3. The first request fails. Which widgets get that error, and why does each widget's retry reach the backend again instead of getting the same error back?
