A price-comparison site crawls shops' product pages every night. Shops ask crawlers to leave a gap between requests to their site (the Crawl-delay in their robots.txt), and ban crawlers that don't. A `Crawler` fetches pages with a pool of workers and keeps track of each host, so that it can crawl many shops at once while leaving each one its gap.

## Your task
There is a bug in the `Crawler`. Fix it so it meets the requirements below.

## Requirements
- `Crawl` fetches every page once, with a pool of `workers` goroutines, and returns an error wrapping every failed fetch. It may be called from several goroutines at once on the same `Crawler`.
- **Requests to the same host start at least `gap` apart**, across all `Crawl` calls on the `Crawler`.
- Requests don't wait longer than that: with a gap of 1s, five pages on one host start at 0s, 1s, 2s, 3s and 4s, and a request to a host that hasn't been asked for anything in the last `gap` starts at once.
- The gap is kept per host: a request waiting for its turn at one host doesn't hold up requests to other hosts.
- Once `ctx` is done, `Crawl` returns straight away with an error that `errors.Is` `ctx.Err()`, and no more pages are fetched.
