## The program
A search box queries three index shards as the user types. 50ms into the search the user types another letter, so the search is cancelled and its results are no longer wanted.

## Questions
1. What does it print? Explain each line.
2. Once `search` has returned, what happens to the three shard queries, and why does the cancel not reach them?
3. A colleague changes only `queryAll`, to `context.WithTimeout(ctx, time.Second)`. What would the program print then, and why?
4. What else has to change so that a cancelled search stops its shard queries straight away? What would it print then?
