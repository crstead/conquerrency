## The program
A travel site caches airlines' fares and refreshes them with a job that runs every few minutes: ten workers go through the routes, and for each one `refresh` asks the airline's fare API for the latest fares, through the airline's SDK. `refresh` retries with backoff if the airline fails. The SDK's `client` retries too, quickly, to smooth over dropped connections. In `run` the airline deploys its fare API just as the job starts, and the API is unavailable for 10 seconds; each call takes 50ms.

## Questions
1. What does it print?
2. `refresh` tries 4 times and the SDK 3. How many calls does the API get for a route that's left stale, and over how long?
3. Suppose the SDK didn't retry at all. What would change in the output, and what does that tell you about what the SDK's retries add during an outage like this?
4. How would you change the program, and where should the retrying be done?
