An airline's gate app keeps passengers at a departure gate until boarding opens. Each passenger's app calls `Board`, which waits until the gate agent opens boarding. The agent can `Hold` boarding for a while, for instance while the jet bridge is checked, and `Open` it again.

## Your task
When boarding opens with a crowd at the gate, only one passenger gets on; everyone else stays waiting at the gate, even though boarding is open. Fix `Gate` so it meets the requirements below.

## Requirements
- **When boarding opens, every passenger waiting at the gate boards**, at once, however many are waiting.
- While boarding is on hold, or before it first opens, no passenger boards: they wait, without using CPU, until it opens.
- A passenger who arrives while boarding is open boards straight away.
- `Boarded` lists the passengers on board in the order they boarded.
