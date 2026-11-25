## The program
A shop's checkout refuses orders above the risk team's limit for the buyer's country. The limits are loaded from the risk team's file on the first checkout.

## Questions
1. What does it print?
2. Only one checkout failed. Why did the others go through, and what state are the rules in from then on?
3. Suppose `Rules` built its limits with `sync.OnceValue` instead, returning the parsed map. What would the program do then, and which behaviour is safer here?
