## The program
A payments company is moving a merchant's saved cards into its card vault, which swaps each card number for a token. The vault allows at most 10 calls in any second and refuses calls over that. `tokeniseAll` calls the vault for all the cards at once, through a `limiter` meant to keep it within that limit. `run` imports 100 cards; each vault call takes 20ms.

## Questions
1. What does it print? Explain both lines.
2. What does `limiter` actually limit? Under what conditions would it happen to keep to the vault's limit?
3. How would you change `tokeniseAll` so it keeps to 10 calls in any second however quickly the vault answers?
