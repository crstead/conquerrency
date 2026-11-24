## The program
A chain of shops has 200 tills connected to a central payment hub. When the hub restarts after an update, every till loses its connection at the same moment and reconnects with `reconnect`, which backs off between attempts. The hub is back after 50ms and can do 50 handshakes at a time, each taking 20ms; a till that arrives while all 50 are in use is turned away and tries again later.

## Questions
1. What does it print? Explain the pattern.
2. One after another, the hub could connect all 200 tills in under a tenth of a second. Why does it take so much longer, and why is the hub overloaded on every attempt?
3. What would you change in `reconnect`, and why does it help?
