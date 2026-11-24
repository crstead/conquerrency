## The program
A city's 300 electric-vehicle charging points report each finished charging session to the network's backend, which bills the driver. While the backend is being redeployed, every charger that finishes a session gets an error and retries with `charger`, which backs off with full jitter. The new backend is up after 50ms and can store 40 reports at a time, each taking 20ms; a report that arrives while all 40 are in use is turned away and tried again later. `run` prints the attempts, grouped by the moment they were made.

## Questions
1. What does it print? Roughly how long would the backend need to store all 300 reports if they arrived one after another?
2. Every charger waits a random time before each retry. Why do the chargers still come back together, wave after wave?
3. A test that runs one charger against a failing backend shows nicely varied waits. Why doesn't it catch this?
4. How would you change `charger` so that chargers that fail together spread out, and what could you do if replaying a charger's waits from its log really matters?
