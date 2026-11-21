## The program
An engineering firm shares its CAD program's floating licences through a pool, and today the pool has a single licence. A batch export holds it for a second; meanwhile a designer opening the program asks for a licence with a 50ms deadline.

## Questions
1. What does it print? Explain how long the designer waits and what they get.
2. `get` checks `ctx.Err()` every time round its loop. Why doesn't that make the designer give up after 50ms?
3. What would happen if the export never put the licence back?
4. How would you change `get` so a waiting caller gives up as soon as its context is done?
