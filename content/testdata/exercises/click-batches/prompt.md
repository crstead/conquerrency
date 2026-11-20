## The program
An analytics service records clicks, groups them into batches of three and uploads each batch to a data warehouse, in a three-stage pipeline. After 300ms the service shuts down: it cancels the context and waits for every stage to finish. `batch` is meant to flush its partial batch on the way out, so that no click is lost.

## Questions
1. What does it print, and how does it end?
2. At the moment of the cancel, what is each stage doing, and what happens to each one next? Is click 7 uploaded?
3. A colleague suggests making the flush a `select` with `<-ctx.Done()`, like `batch`'s other send. What would the program do then?
4. How would you restructure the shutdown so that every click recorded is uploaded and the program ends cleanly?
