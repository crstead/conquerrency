## The program
An online shop's order service ships its logs to a log aggregator in batches. `collect` groups the lines into batches of three, and `upload` sends each batch on, which takes 10ms. `run` ships seven lines and returns what the aggregator received.

## Questions
1. What does it print? Which log lines does the aggregator get, and how many times each?
2. Explain why, in terms of what `out <- batch` hands over and what `batch = batch[:0]` keeps.
3. Is it a data race? Would a buffered `out`, or a faster aggregator, fix it?
4. How would you fix it?
