## The program
A cinema sells the 40 seats of a screening; 50 customers try to book at the same moment, while a board in the foyer shows how many seats have gone.

## Questions
1. What does it print? `Hall` has no mutex, and `Book` is called from 50 goroutines at once: why is no seat ever sold twice?
2. What is wrong with `Sold`, and how would you write it instead?
3. What happens to a customer who calls `Book` after the hall has been closed?
