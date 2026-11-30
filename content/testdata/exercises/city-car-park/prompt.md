## The program
A city-centre car park lets cars in through a barrier run by a `CarPark`. When the car park is full, arriving cars queue at the barrier until a car leaves. `run` fills a two-space car park, has three more cars queue, and lets one car out.

## Questions
1. What does it print? Explain how the car park gets into that state.
2. A colleague suggests replacing `Broadcast` with `Signal` in `Leave`, since only one space frees up at a time. Would that make the car park correct? Why or why not?
3. Fix `Enter`, and explain why your fix works.
