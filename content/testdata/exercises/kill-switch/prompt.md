## The program
A trading desk's risk engine checks every price tick from the market feed against the desk's limits. It also watches a kill switch: when the head of the desk presses it, the engine must stop at once. In this run, 1,000 ticks are already queued when the switch is pressed.

## Questions
1. Roughly how many ticks does `watch` check before it stops? Would it make a difference if the `halt` case came first in the `select`?
2. A colleague worries that the engine falls behind the feed on busy days, and changes the loop so that it first takes a tick if one is ready (a `select` on `ticks` alone with a `default`), and only when none is ready waits on both channels. What happens to the kill switch now, in this run and on a busy day when ticks arrive faster than the engine checks them?
3. The desk wants the opposite: a press of the kill switch should win over any queued ticks. How would you write the loop?
