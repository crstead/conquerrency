## The program
A recipe app suggests dinners for a busy evening with a two-stage pipeline, `recipes` then `onlyQuick`, and shows whatever it finds within 175ms.

## Questions
1. What happens when you run it? Say what each of the three goroutines is doing at the end.
2. Both stages watch `ctx.Done()` at every blocking step. Which part of the pipeline's shutdown is still missing?
3. How would you fix it, and what would the program print then?
