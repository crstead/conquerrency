## The program
A delivery app geocodes the addresses on a batch of orders. Three of today's ten addresses are unknown to the geocoding service.

## Questions
1. What does it print? Which addresses are looked up, and can that change from run to run?
2. Is anything left running when `geocodeAll` returns? Explain the goroutine count.
3. What is the smallest fix, and what does the program then print?
