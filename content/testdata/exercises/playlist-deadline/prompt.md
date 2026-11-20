## The program
A music app builds a quick playlist with a two-stage pipeline, `songs` then `onlyShort`, and takes whatever it finds within 175ms.

## Questions
1. What happens when you run it? Say what each of the three goroutines is doing at the end.
2. Both stages watch `ctx.Done()` at every blocking step. Which part of the pipeline's shutdown is still missing?
3. How would you fix it, and what would the program print then?
