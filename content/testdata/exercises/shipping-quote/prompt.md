An online shop shows a shipping quote at checkout. The carrier's quoting API is slow and charges per call, and shoppers often have the same cart open in several tabs, so `Quoter` makes concurrent quotes for one cart share a single carrier call. Each quote request has a context that's cancelled when the shopper closes the tab or navigates away.

## Your task
Shoppers sometimes see "quote cancelled" at checkout, though they cancelled nothing. It happens when they had the same cart open in another tab and closed that tab while the quote was loading. Fix `Quoter` so it meets the requirements below.

## Requirements
- Concurrent `Quote` calls for the same cart share one carrier call: they all get its quote, or all get its error.
- **A caller whose `ctx` is done gets `ctx.Err()` straight away, and that doesn't affect anyone else sharing the call**: the others still get the quote when it comes.
- The carrier call isn't cut short by any caller leaving. It has `carrierTimeout` (10s) of its own, and callers still waiting when it times out get its error.
- Once a carrier call has finished, the next `Quote` for that cart calls the carrier again. Quotes for different carts don't wait for each other.
