An API gateway checks every login token against the signing keys of the company's identity provider. A `Verifier` fetches the keys the first time it needs them.

## Your task
After the identity provider had a short outage while the gateway was starting, every login failed with the same fetch error until the gateway was restarted. The example test fails. Fix `Verifier` so it meets the requirements below.

## Requirements
- `Verify` is called from many request handlers at once.
- `New` doesn't fetch the keys; the first `Verify` does.
- **If fetching the keys fails, that `Verify` returns the error (so `errors.Is` finds it), and a later call fetches them again.** Once a fetch has succeeded, the keys are never fetched again.
- The identity provider never gets two key requests at once from one `Verifier`.
- A call that arrives while the keys are being fetched waits for that fetch, and uses its keys if it succeeds. If it fails, the call may return that error or fetch again itself.
- `Verify` returns `ErrBadToken` for a token the keys don't match.
