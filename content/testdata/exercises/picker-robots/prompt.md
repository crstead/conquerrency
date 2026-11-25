## The program
In a warehouse, picking robots share two-lane aisles. Each robot's onboard controller runs in its own goroutine, and a traffic controller for the aisle runs the ticks: it shows both robots the aisle, collects their moves and carries them out together. In this run robot A, heading up the aisle, meets robot B, heading down it, head-on in lane 0. Both run the same software.

## Questions
1. What does it print? Why don't the robots get past each other, and would they with more ticks?
2. When the run stops, what has each of the three goroutines been doing all along? Is this a deadlock?
3. How would you change the robots' driving logic so two of them meeting like this always get past each other? Does it have to involve randomness?
