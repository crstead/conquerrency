A cookery school sells places on its classes online. Each `Class` has a fixed number of places, and `Book` takes the fee by card before confirming a place.

## Your task
Popular classes get overbooked: when booking opens, more customers are confirmed than the class has places, and the example test fails. Fix `Class` so it meets the requirements below.

## Requirements
- `Book`, `Cancel` and `Booked` are called from many goroutines at once.
- **A class never has more customers booked than it has places**, however many book at the same moment.
- When there are enough people trying, every place is filled.
- A customer who is told the class is full (`ErrFull`) is never charged.
- If the charge fails, `Book` returns its error and no place is taken.
- `Cancel` gives a booked place back.
