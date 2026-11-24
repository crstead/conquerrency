## The program
A company's back office checks staff roles on every request. Roles come from the company directory, which is slow, so `roles` makes concurrent lookups for the same user share one directory call. `run` plays a moment when dana opens her profile while two of her refunds are being checked.

## Questions
1. Is anything wrong with it? If so, which accesses conflict?
2. Each request gets its roles from its own call to `roles`. How do they end up sharing memory, and why would it be fine if the three requests came one after another?
3. What could a refund check get wrong because of it?
4. How would you fix it? Where would you put the fix so that the next handler someone writes can't bring it back?
