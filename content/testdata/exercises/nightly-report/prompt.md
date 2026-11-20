## The program
Every night a job queries three figures at the same time and saves them as one report. The queries all succeed.

## Questions
1. What does it print, and why?
2. Three goroutines write into `r` and `buildReport` then reads it, with no mutex. Is that a data race? Why or why not?
3. What is the smallest fix, and what does the program print then?
