## The program
A load balancer routes each request by looking up a routing table, under a readers-writer lock the team wrote themselves. Each request holds the read lock while it is being proxied, and an operator's update takes the write lock to swap in a new table. In this run, an operator moves the `eu` traffic to a new pool while requests keep coming in, each arriving before the one before it has finished.

## Questions
1. What does it print? The update is waiting from just after request 1. Why do requests 2 to 5 all still route with the old table?
2. In production, requests overlap like this all day. What happens to an operator's updates then?
3. What would be different under the same traffic if `Table` used a `sync.RWMutex` instead of `RWLock`?
4. Change `RWLock` so updates can't be held up like this. Does your change bring a risk of its own?
