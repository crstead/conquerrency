## The program
A database pool has a single connection. A slow report holds it for a second; meanwhile a web request asks for a connection with a 50ms deadline.

## Questions
1. What does it print? Explain how long the request waits and what it gets.
2. `get` checks `ctx.Err()` every time round its loop. Why doesn't that make the request give up after 50ms?
3. What would happen if the report never put the connection back?
4. How would you change `get` so a waiting caller gives up as soon as its context is done?
