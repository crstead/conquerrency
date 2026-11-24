## The program
A courier firm's dispatchers watch their vans on a live map. A gateway collects the vans' GPS pings and `forward` sends them to the map in batches, so that the map's API isn't called for every ping, but no ping should wait more than `maxWait` to be sent. `run` plays a quiet night with one van on the road.

## Questions
1. What does it print? How old is the van's first position by the time the map gets it?
2. What does `maxWait` actually limit in `forward`? When does its case ever fire?
3. Fix `forward` so that no ping waits more than `maxWait`, and say what it prints then.
