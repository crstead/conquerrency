## The program
A travel site searches three booking suppliers for hotel rooms in a city. 50ms into the search the user changes the dates, so the search is cancelled and its results are no longer wanted.

## Questions
1. What does it print? Explain each line.
2. Once `search` has returned, what happens to the three supplier queries, and why does the cancel not reach them?
3. A colleague changes only `queryAll`, to `context.WithTimeout(ctx, time.Second)`. What would the program print then, and why?
4. What else has to change so that a cancelled search stops its supplier queries straight away? What would it print then?
