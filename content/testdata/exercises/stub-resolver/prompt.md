An office network's DNS forwarder sends every query to all of its upstream resolvers at once and answers with the first address any of them finds, so one slow or broken upstream doesn't slow down every web page. `Resolve` is called once per query, for every machine on the network.

## Your task
Since the forwarder started asking all its upstreams, its memory use has grown all day, every day, until it's restarted, and the number of goroutines it reports goes up by about two with every query. Fix `Resolve` so it meets the requirements below.

## Requirements
- Every upstream is asked at once, and `Resolve` returns the first address any of them finds, as soon as it has it.
- An upstream that fails doesn't decide the answer: `Resolve` goes on waiting for the others. If they all fail, it returns an error wrapping each of their errors.
- When `Resolve` returns, the upstreams still working are cancelled through their `ctx`.
- **Once every upstream has returned, nothing `Resolve` started is left behind**, whichever upstream won.
- If the caller's `ctx` is done first, `Resolve` returns an error wrapping `ctx.Err()`.
