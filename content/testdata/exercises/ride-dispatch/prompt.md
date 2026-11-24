## The program
A ride-hailing service sends each ride offer to the drivers' apps connected to a dispatch `Hub`. The hub keeps its set of drivers in one owner goroutine, `run`, so there's no mutex: drivers connect and disconnect, and the dispatcher sends offers, over channels. In `run`, five drivers are on shift, and one of them, Eli, finishes his shift after two offers.

## Questions
1. What happens when you run it? Say where each goroutine is at the end.
2. Eli's app does the right thing and disconnects when he leaves. Why doesn't that help?
3. A colleague suggests giving `unregister` a buffer, so that `Disconnect` never has to wait for the hub. Would that fix it?
4. How would you fix the hub, keeping the owner goroutine? What does your fix do with a driver whose app is merely slow?
