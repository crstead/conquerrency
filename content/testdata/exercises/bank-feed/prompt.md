## The program
An accounting app imports each customer's bank feed into their books. `importFeed` groups the transactions into journals, and the bookkeeping system only accepts journals in sequence. Posting is slow, so `importFeed` posts each journal in the background to keep up with the feed. `run` plays the end of a day's feed.

## Questions
1. What does it print?
2. Explain each line: why is a journal rejected, and why does `importFeed` return with what it reports?
3. What is lost, and what would happen if the service shut down as soon as `importFeed` returned?
4. Fix `importFeed` so that journals reach the books in order and nothing is lost, without making the feed wait for each post. Say what it prints then.
