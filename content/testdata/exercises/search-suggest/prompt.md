## The program
An online shop's search box shows suggestions from a paid API, which allows at most 10 calls in any second and charges a penalty for every call over that. A `bucket` keeps the shop within the limit: a refill goroutine adds a token every tenth of a second, and each call waits for one. In `run` the shop is quiet for a little over two and a half seconds, then a newsletter goes out and 30 shoppers start typing at once.

## Questions
1. What does it print? Does the shop keep to the API's limit?
2. How many tokens are in the bucket when the shoppers start typing, and why?
3. The refill adds only ten tokens a second. How can more than ten calls get through in one second? Would it happen if the shop had been busy just before?
4. How would you change the limiter so it never lets more than 10 calls through in any second, while still letting the first calls after a quiet spell go straight away?
